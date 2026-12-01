package middleware

import (
	"go-fiber-gorm/helpers"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Authentication Middleware
func AuthMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {

		// Ambil Authorization Header
		authHeader := c.Get("Authorization")

		if authHeader == "" {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Authorization token is required",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Format: Bearer <token>
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid authorization format",
				Status:  fiber.StatusUnauthorized,
			})
		}

		tokenString := parts[1]

		// Ambil JWT Secret dari environment
		jwtSecret := os.Getenv("JWT_SECRET")

		if jwtSecret == "" {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "JWT secret is not configured",
				Status:  fiber.StatusInternalServerError,
			})
		}

		// Parse dan validasi JWT
		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (interface{}, error) {

				// Pastikan menggunakan algoritma HS256
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}

				return []byte(jwtSecret), nil
			},
			jwt.WithValidMethods([]string{"HS256"}),
		)

		if err != nil || !token.Valid {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid or expired token",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Ambil JWT Claims
		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid token claims",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Ambil user ID
		userID, ok := claims["user_id"].(float64)

		if !ok || userID <= 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid user ID in token",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Simpan informasi user ke Fiber Context
		c.Locals("user_id", uint(userID))
		c.Locals("email", claims["email"])
		c.Locals("role", claims["role"])

		// Lanjutkan ke handler berikutnya
		return c.Next()
	}
}
