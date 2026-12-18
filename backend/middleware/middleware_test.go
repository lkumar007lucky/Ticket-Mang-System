package middleware

import (
	"net/http/httptest"
	"testing"

	"employee-support-portal/models"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

func TestExtractBearer(t *testing.T) {
	good := map[string]string{"Bearer abc": "abc", "bearer  xyz ": "xyz", "BEARER t": "t"}
	for h, want := range good {
		if got, ok := ExtractBearer(h); !ok || got != want {
			t.Errorf("%q => %q,%v", h, got, ok)
		}
	}
	for _, h := range []string{"", "abc", "Basic abc", "Bearer", "Bearer   "} {
		if _, ok := ExtractBearer(h); ok {
			t.Errorf("%q should fail", h)
		}
	}
}

func TestRoleAllowed(t *testing.T) {
	if !RoleAllowed("ADMIN", "ADMIN") || RoleAllowed("EMPLOYEE", "SUPPORT", "ADMIN") || RoleAllowed("", "ADMIN") {
		t.Error("RoleAllowed wrong")
	}
}

// Exercises RequireRoles through a real Fiber app with a stub "auth" step.
func TestRequireRolesHTTP(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: utils.ErrorHandler})
	app.Use(func(c *fiber.Ctx) error {
		if r := c.Get("X-Test-Role"); r != "" {
			c.Locals(userKey, &models.User{ID: 1, Role: r})
		}
		return c.Next()
	})
	app.Get("/staff", RequireRoles(models.RoleSupport, models.RoleAdmin), func(c *fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/admin", RequireRoles(models.RoleAdmin), func(c *fiber.Ctx) error { return c.SendString("ok") })

	cases := []struct {
		path, role string
		want       int
	}{
		{"/staff", "", 401}, {"/staff", "EMPLOYEE", 403}, {"/staff", "SUPPORT", 200}, {"/staff", "ADMIN", 200},
		{"/admin", "EMPLOYEE", 403}, {"/admin", "SUPPORT", 403}, {"/admin", "ADMIN", 200},
	}
	for _, c := range cases {
		req := httptest.NewRequest("GET", c.path, nil)
		if c.role != "" {
			req.Header.Set("X-Test-Role", c.role)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != c.want {
			t.Errorf("%s as %q: got %d want %d", c.path, c.role, resp.StatusCode, c.want)
		}
	}
}
