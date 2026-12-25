package protected

import (
	"net/mail"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"somat_be/config/middleware"
	"somat_be/model"
	"somat_be/pkg/exception"
	"somat_be/pkg/password"
	"somat_be/repository"
)

type ProfileController struct {
	userRepo repository.UserRepository
	predRepo repository.PredictionRepository
}

func NewProfileController(userRepo repository.UserRepository, predRepo repository.PredictionRepository) *ProfileController {
	return &ProfileController{
		userRepo: userRepo,
		predRepo: predRepo,
	}
}

type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func isHistoryVerified(h model.PredictionHistory) bool {
	if h.OverallStatus == "REJECTED_NON_PLANT" {
		return false
	}
	if h.Branch == "NO_BOX" {
		return true
	}
	if h.AcceptedCount > 0 {
		return true
	}
	return h.OverallStatus == "SUPPORTED_AGREEMENT" || h.OverallStatus == "KNOWN"
}

func (c *ProfileController) GetProfile(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	user, err := c.userRepo.FindByID(userID)
	if err != nil || user == nil {
		return exception.SendError(ctx, fiber.StatusNotFound, "Akun pengguna tidak ditemukan")
	}

	totalChecks := 0
	verifiedCount := 0
	reviewCount := 0
	var lastCheckAt *time.Time

	if c.predRepo != nil {
		if histories, hErr := c.predRepo.FindByUserID(userID); hErr == nil {
			totalChecks = len(histories)
			for i, h := range histories {
				if i == 0 {
					t := h.CreatedAt
					lastCheckAt = &t
				}
				if isHistoryVerified(h) {
					verifiedCount++
				} else {
					reviewCount++
				}
			}
		}
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "Profil berhasil dimuat", fiber.Map{
		"id":         user.ID,
		"name":       user.Name,
		"email":      user.Email,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
		"stats": fiber.Map{
			"total_checks":   totalChecks,
			"verified_count": verifiedCount,
			"review_count":   reviewCount,
			"last_check_at":  lastCheckAt,
		},
	})
}

func (c *ProfileController) UpdateProfile(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	var req UpdateProfileRequest
	if err := ctx.BodyParser(&req); err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Format permintaan tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Name == "" || len(req.Name) > 100 {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Nama lengkap wajib diisi (maksimal 100 karakter)")
	}
	if req.Email == "" || len(req.Email) > 150 {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Alamat email wajib diisi (maksimal 150 karakter)")
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Format alamat email tidak valid")
	}

	user, err := c.userRepo.FindByID(userID)
	if err != nil || user == nil {
		return exception.SendError(ctx, fiber.StatusNotFound, "Akun pengguna tidak ditemukan")
	}

	if req.Email != strings.ToLower(user.Email) {
		existing, _ := c.userRepo.FindByEmail(req.Email)
		if existing != nil && existing.ID != user.ID {
			return exception.SendError(ctx, fiber.StatusConflict, "Alamat email sudah digunakan akun lain")
		}
	}

	user.Name = req.Name
	user.Email = req.Email

	if err := c.userRepo.Update(user); err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Gagal menyimpan perubahan profil")
	}

	token, err := middleware.GenerateToken(user.ID, user.Email, user.Name)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Profil tersimpan, tetapi gagal memperbarui token sesi")
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "Profil berhasil diperbarui", fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":         user.ID,
			"name":       user.Name,
			"email":      user.Email,
			"created_at": user.CreatedAt,
			"updated_at": user.UpdatedAt,
		},
	})
}

func (c *ProfileController) ChangePassword(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	var req ChangePasswordRequest
	if err := ctx.BodyParser(&req); err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Format permintaan tidak valid")
	}

	if req.CurrentPassword == "" {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Kata sandi saat ini wajib diisi")
	}
	if len(req.NewPassword) < 6 {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Kata sandi baru minimal 6 karakter")
	}
	if len(req.NewPassword) > 72 {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Kata sandi baru maksimal 72 byte")
	}
	if req.NewPassword == req.CurrentPassword {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Kata sandi baru harus berbeda dari kata sandi saat ini")
	}

	user, err := c.userRepo.FindByID(userID)
	if err != nil || user == nil {
		return exception.SendError(ctx, fiber.StatusNotFound, "Akun pengguna tidak ditemukan")
	}

	if !password.CheckPassword(user.Password, req.CurrentPassword) {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Kata sandi saat ini tidak sesuai")
	}

	hashed, err := password.HashingPassword(req.NewPassword)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Gagal mengenkripsi kata sandi baru")
	}

	user.Password = hashed
	if err := c.userRepo.Update(user); err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Gagal memperbarui kata sandi")
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "Kata sandi berhasil diperbarui", nil)
}
