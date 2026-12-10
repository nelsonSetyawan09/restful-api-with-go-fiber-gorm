package middleware

import (
	"go-fiber-gorm/helpers"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// Authentication Middleware
func AuthMiddleware() fiber.Handler {

	return func(c fiber.Ctx) error {

		authHeader := c.Get("Authorization")

		if authHeader == "" {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Authorization token is required",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Bearer token
		parts := strings.Fields(authHeader)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], helpers.GetTokenType()) {

			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid authorization format",
				Status:  fiber.StatusUnauthorized,
			})
		}

		tokenString := parts[1]

		// Parse JWT
		claims, err := helpers.ParseJWT(tokenString)

		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid or expired token",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Only access token is allowed
		if claims.TokenType != "access" {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid token type",
				Status:  fiber.StatusUnauthorized,
			})
		}

		if claims.UserID == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid user ID in token",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Store authenticated user information
		c.Locals("user_id", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}
