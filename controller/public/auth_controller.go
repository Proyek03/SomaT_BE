package public

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"somat_be/config/middleware"
	"somat_be/model"
	"somat_be/pkg/exception"
	"somat_be/pkg/password"
	"somat_be/repository"
)

type AuthController struct {
	userRepo repository.UserRepository
}

func NewAuthController(userRepo repository.UserRepository) *AuthController {
	return &AuthController{userRepo: userRepo}
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *AuthController) Register(ctx *fiber.Ctx) error {
	var req RegisterRequest
	if err := ctx.BodyParser(&req); err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Name = strings.TrimSpace(req.Name)

	if req.Name == "" || req.Email == "" || len(req.Password) < 6 {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Name, email, and password (min 6 chars) are required")
	}

	existingUser, _ := c.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return exception.SendError(ctx, fiber.StatusConflict, "Email already registered")
	}

	hashedPassword, err := password.HashingPassword(req.Password)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to hash password")
	}

	user := model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := c.userRepo.Create(&user); err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to register user")
	}

	return exception.SendSuccess(ctx, fiber.StatusCreated, "Registration successful", fiber.Map{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}

func (c *AuthController) Login(ctx *fiber.Ctx) error {
	var req LoginRequest
	if err := ctx.BodyParser(&req); err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	user, err := c.userRepo.FindByEmail(req.Email)
	if err != nil || user == nil {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Invalid email or password")
	}

	if !password.CheckPassword(user.Password, req.Password) {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Invalid email or password")
	}

	token, err := middleware.GenerateToken(user.ID, user.Email, user.Name)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to generate authentication token")
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "Login successful", fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}
