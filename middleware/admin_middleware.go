package middleware

import (
	"go-fiber-gorm/helpers"

	"github.com/gofiber/fiber/v3"
)

// Admin Authorization Middleware
func AdminMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {

		// Ambil role dari AuthMiddleware
		role, ok := c.Locals("role").(string)

		// Pastikan user adalah admin
		if !ok || role != "admin" {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Access denied. Admin only",
				Status:  fiber.StatusForbidden,
			})
		}

		return c.Next()
	}
}
