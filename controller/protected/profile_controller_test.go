package protected

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"somat_be/model"
	"somat_be/pkg/password"
)

type mockUserRepo struct {
	users map[uint]*model.User
}

func (m *mockUserRepo) Create(u *model.User) error {
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepo) FindByEmail(email string) (*model.User, error) {
	for _, u := range m.users {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *mockUserRepo) FindByID(id uint) (*model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return u, nil
}

func (m *mockUserRepo) Update(u *model.User) error {
	m.users[u.ID] = u
	return nil
}

type mockPredRepo struct {
	items []model.PredictionHistory
}

func (m *mockPredRepo) Create(p *model.PredictionHistory) error { return nil }
func (m *mockPredRepo) FindByUserID(userID uint) ([]model.PredictionHistory, error) {
	return m.items, nil
}
func (m *mockPredRepo) FindByIDAndUserID(id, userID uint) (*model.PredictionHistory, error) {
	return nil, errors.New("not found")
}
func (m *mockPredRepo) Delete(id, userID uint) error { return nil }

func setupProfileTestApp(uRepo *mockUserRepo, pRepo *mockPredRepo, userID uint) *fiber.App {
	app := fiber.New()
	ctrl := NewProfileController(uRepo, pRepo)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})
	app.Get("/api/profile", ctrl.GetProfile)
	app.Put("/api/profile", ctrl.UpdateProfile)
	app.Put("/api/profile/password", ctrl.ChangePassword)
	return app
}

func TestProfileEndpoints(t *testing.T) {
	hash, err := password.HashingPassword("secret123")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}

	now := time.Now()
	uRepo := &mockUserRepo{
		users: map[uint]*model.User{
			1: {ID: 1, Name: "Dita", Email: "dita@somat.id", Password: hash, CreatedAt: now, UpdatedAt: now},
			2: {ID: 2, Name: "Budi", Email: "budi@somat.id", Password: hash, CreatedAt: now, UpdatedAt: now},
		},
	}
	pRepo := &mockPredRepo{
		items: []model.PredictionHistory{
			{ID: 10, UserID: 1, Branch: "BOX", AcceptedCount: 2, ReviewCount: 1, OverallStatus: "SUPPORTED_AGREEMENT", CreatedAt: now},
			{ID: 9, UserID: 1, Branch: "BOX", AcceptedCount: 0, ReviewCount: 2, OverallStatus: "LOW_REGION_SUPPORT_UNCERTAIN", CreatedAt: now.Add(-time.Hour)},
		},
	}

	app := setupProfileTestApp(uRepo, pRepo, 1)

	// 1. GET /api/profile
	req := httptest.NewRequest("GET", "/api/profile", nil)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET /api/profile expected 200, got %d (err=%v)", resp.StatusCode, err)
	}
	var getBody map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&getBody)
	data := getBody["data"].(map[string]any)
	stats := data["stats"].(map[string]any)
	if int(stats["total_checks"].(float64)) != 2 || int(stats["verified_count"].(float64)) != 1 || int(stats["review_count"].(float64)) != 1 {
		t.Fatalf("unexpected profile stats: %+v", stats)
	}

	// 2. PUT /api/profile duplicate email -> 409
	dupPayload := bytes.NewBufferString(`{"name":"Dita Baru","email":"budi@somat.id"}`)
	req = httptest.NewRequest("PUT", "/api/profile", dupPayload)
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d", resp.StatusCode)
	}

	// 3. PUT /api/profile success -> 200 + updated user + fresh token
	okPayload := bytes.NewBufferString(`{"name":"Dita Petani","email":"dita.baru@somat.id"}`)
	req = httptest.NewRequest("PUT", "/api/profile", okPayload)
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for valid profile update, got %d", resp.StatusCode)
	}
	if uRepo.users[1].Name != "Dita Petani" || uRepo.users[1].Email != "dita.baru@somat.id" {
		t.Fatalf("user not updated: %+v", uRepo.users[1])
	}

	// 4. PUT /api/profile/password wrong current password -> 401
	wrongPwd := bytes.NewBufferString(`{"current_password":"wrong","new_password":"newpassword123"}`)
	req = httptest.NewRequest("PUT", "/api/profile/password", wrongPwd)
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong current password, got %d", resp.StatusCode)
	}

	// 5. PUT /api/profile/password > 72 bytes -> 400
	longPwd := bytes.NewBufferString(`{"current_password":"secret123","new_password":"` + strings.Repeat("a", 73) + `"}`)
	req = httptest.NewRequest("PUT", "/api/profile/password", longPwd)
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for >72 byte password, got %d", resp.StatusCode)
	}

	// 6. PUT /api/profile/password success -> 200 and bcrypt updated
	okPwd := bytes.NewBufferString(`{"current_password":"secret123","new_password":"newpassword123"}`)
	req = httptest.NewRequest("PUT", "/api/profile/password", okPwd)
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for valid password change, got %d", resp.StatusCode)
	}
	if !password.CheckPassword(uRepo.users[1].Password, "newpassword123") {
		t.Fatalf("password hash did not update to new password")
	}
}
