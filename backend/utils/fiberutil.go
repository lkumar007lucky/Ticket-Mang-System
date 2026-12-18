package utils

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func asFiber(err error, target **fiber.Error) bool { return errors.As(err, target) }

// ParamID parses a positive integer route parameter.
func ParamID(c *fiber.Ctx, name string) (int64, error) {
	id, err := strconv.ParseInt(c.Params(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, BadRequest("Invalid " + name)
	}
	return id, nil
}

// ParsePaging returns sane page/limit values (default 1/20, max limit 100).
func ParsePaging(page, limit string) (int, int) {
	p, _ := strconv.Atoi(page)
	l, _ := strconv.Atoi(limit)
	if p < 1 {
		p = 1
	}
	if l < 1 {
		l = 20
	}
	if l > 100 {
		l = 100
	}
	return p, l
}

// BindJSON decodes the body strictly enough to give a clear message on malformed JSON.
func BindJSON(c *fiber.Ctx, dst any) error {
	if err := c.BodyParser(dst); err != nil {
		return BadRequest("Request body must be valid JSON")
	}
	return nil
}
