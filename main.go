package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"somat_be/config"
	"somat_be/config/database"
	"somat_be/pkg/exception"
	"somat_be/routes"
)

func main() {
	app := fiber.New(fiber.Config{
		ErrorHandler: exception.ErrHandler,
		BodyLimit:    25 * 1024 * 1024, // 25MB file upload limit
	})

	// Middlewares
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))
	app.Use(cors.New(config.Cors))
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path}\n",
	}))

	// Disable browser caching for frontend static files
	app.Use(func(c *fiber.Ctx) error {
		c.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		c.Set("Pragma", "no-cache")
		c.Set("Expires", "0")
		return c.Next()
	})

	// Serve Frontend Web UI (SomaT_FE) & Uploads
	app.Static("/uploads", "./uploads")
	app.Static("/", "../SomaT_FE")

	// Initialize Database connection
	db := database.SqlDBPooled(config.DBConnection)

	// Initialize routes and dependencies
	routes.Init(db)
	if err := routes.Router(app); err != nil {
		log.Fatalf("Failed to initialize router: %v", err)
	}

	log.Printf("SomaT Backend service running on port :%s\n", config.Port)
	if err := app.Listen(":" + config.Port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
