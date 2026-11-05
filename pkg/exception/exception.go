package exception

import (
	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Code    int         `json:"code"`
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func SendSuccess(ctx *fiber.Ctx, code int, message string, data interface{}) error {
	return ctx.Status(code).JSON(Response{
		Code:    code,
		Success: true,
		Message: message,
		Data:    data,
	})
}

func SendError(ctx *fiber.Ctx, code int, message string) error {
	return ctx.Status(code).JSON(Response{
		Code:    code,
		Success: false,
		Message: message,
		Data:    nil,
	})
}

func ErrHandler(ctx *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error: " + err.Error()

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return SendError(ctx, code, message)
}
