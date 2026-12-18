package middleware

import (
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

// RoleAllowed is the pure role check used by RequireRoles.
func RoleAllowed(role string, allowed ...string) bool {
	for _, a := range allowed {
		if role == a {
			return true
		}
	}
	return false
}

// RequireRoles must run after Auth.
func RequireRoles(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		u := CurrentUser(c)
		if u == nil {
			return utils.Unauthorized("Authentication required")
		}
		if !RoleAllowed(u.Role, roles...) {
			return utils.Forbidden("You do not have permission to perform this action")
		}
		return c.Next()
	}
}
