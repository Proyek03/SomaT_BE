package config

import (
	"github.com/gofiber/fiber/v2/middleware/cors"
)

var Cors = cors.Config{
	AllowOrigins:     "*",
	AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
	AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
	ExposeHeaders:    "Content-Length",
	AllowCredentials: false,
}
