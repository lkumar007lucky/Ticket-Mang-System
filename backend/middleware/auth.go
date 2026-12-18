// Package middleware contains JWT authentication and role checks.
package middleware

import (
	"strings"

	"employee-support-portal/models"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

const userKey = "currentUser"

// ExtractBearer pulls the token out of an "Authorization: Bearer <token>" header value.
func ExtractBearer(h string) (string, bool) {
	parts := strings.SplitN(strings.TrimSpace(h), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}

// Auth verifies the JWT, loads the user from the database (so deactivation takes effect at once)
// and stores it in the request context.
func Auth(auth *services.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tok, ok := ExtractBearer(c.Get("Authorization"))
		if !ok {
			return utils.Unauthorized("Missing or malformed Authorization header")
		}
		u, err := auth.Authenticate(c.UserContext(), tok)
		if err != nil {
			return err
		}
		c.Locals(userKey, u)
		return c.Next()
	}
}

// CurrentUser returns the authenticated user set by Auth.
func CurrentUser(c *fiber.Ctx) *models.User {
	u, _ := c.Locals(userKey).(*models.User)
	return u
}
