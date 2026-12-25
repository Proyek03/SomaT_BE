package routes

import (
	"github.com/gofiber/fiber/v2"
	"somat_be/config/middleware"
)

func Router(app *fiber.App) error {
	api := app.Group("/api")

	// Public Routes
	auth := api.Group("/auth")
	auth.Post("/register", AuthController.Register)
	auth.Post("/login", AuthController.Login)

	// Protected Routes (JWT required)
	protected := api.Group("/", middleware.Protected())

	// Prediction endpoints
	protected.Post("/predict", PredictionController.Predict)
	protected.Get("/predict/explain/:id", PredictionController.ExplainRegion)
	protected.Get("/predict/explain", PredictionController.ExplainRegion)

	// History endpoints
	history := protected.Group("/history")
	history.Get("/", HistoryController.GetHistory)
	history.Get("/:id", HistoryController.GetHistoryDetail)
	history.Delete("/:id", HistoryController.DeleteHistory)

	// Profile endpoints
	profile := protected.Group("/profile")
	profile.Get("/", ProfileController.GetProfile)
	profile.Put("/", ProfileController.UpdateProfile)
	profile.Put("/password", ProfileController.ChangePassword)

	return nil
}
