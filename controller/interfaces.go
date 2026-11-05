package controller

import "github.com/gofiber/fiber/v2"

type AuthController interface {
	Register(ctx *fiber.Ctx) error
	Login(ctx *fiber.Ctx) error
}

type PredictionController interface {
	Predict(ctx *fiber.Ctx) error
	ExplainRegion(ctx *fiber.Ctx) error
}

type HistoryController interface {
	GetHistory(ctx *fiber.Ctx) error
	GetHistoryDetail(ctx *fiber.Ctx) error
	DeleteHistory(ctx *fiber.Ctx) error
}
