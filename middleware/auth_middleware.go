package middleware

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// Authentication Middleware
func AuthMiddleware(db *gorm.DB) fiber.Handler {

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

		// Cari user berdasarkan public ID di token
		var user entity.User

		err = db.WithContext(c.Context()).
			Where("public_id = ?", claims.Subject).
			First(&user).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid or expired token",
				Status:  fiber.StatusUnauthorized,
			})
		}

		if err != nil {
			return helpers.SendInternalError(c, "Failed to authenticate", err)
		}

		// Store authenticated user information
		c.Locals("user_id", user.ID)
		c.Locals("email", user.Email)
		c.Locals("role", user.Role)

		return c.Next()
	}
}
