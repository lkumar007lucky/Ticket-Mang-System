package utils

import (
	"math"

	"github.com/gofiber/fiber/v2"
)

type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func NewMeta(page, limit, total int) Meta {
	return Meta{Page: page, Limit: limit, Total: total, TotalPages: int(math.Ceil(float64(total) / float64(limit)))}
}

func OK(c *fiber.Ctx, data any) error {
	return c.JSON(fiber.Map{"data": data})
}

func Created(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": data})
}

func List(c *fiber.Ctx, data any, meta any) error {
	return c.JSON(fiber.Map{"data": data, "meta": meta})
}

// ErrorHandler renders every error in the consistent {"error": {...}} format.
func ErrorHandler(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if asFiber(err, &fe) {
		code := "BAD_REQUEST"
		switch fe.Code {
		case fiber.StatusNotFound:
			code = "NOT_FOUND"
		case fiber.StatusMethodNotAllowed:
			code = "METHOD_NOT_ALLOWED"
		case fiber.StatusRequestEntityTooLarge:
			code = "PAYLOAD_TOO_LARGE"
		case fiber.StatusTooManyRequests:
			code = "RATE_LIMITED"
		}
		return c.Status(fe.Code).JSON(fiber.Map{"error": NewError(fe.Code, code, fe.Message)})
	}
	ae := AsAppError(err)
	return c.Status(ae.Status).JSON(fiber.Map{"error": ae})
}
