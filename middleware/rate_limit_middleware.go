package middleware

import (
	"fmt"
	"go-fiber-gorm/helpers"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

// Membuat limiter terpisah berdasarkan HTTP method.
func newMethodRateLimiters(
	limits map[string]int,
	keyGenerator func(fiber.Ctx) string,
) map[string]fiber.Handler {

	limiters := make(map[string]fiber.Handler)

	for method, max := range limits {
		limiters[method] = limiter.New(limiter.Config{
			Max:        max,
			Expiration: time.Minute,

			KeyGenerator: keyGenerator,

			LimitReached: func(c fiber.Ctx) error {
				return helpers.SendResponse(c, helpers.APIResponse{
					Status:  fiber.StatusTooManyRequests,
					Message: "Too many requests. Please try again later.",
				})
			},
		})
	}

	return limiters
}

// Rate limit berdasarkan IP untuk semua API.
func IPRateLimitMiddleware() fiber.Handler {

	limiters := newMethodRateLimiters(
		map[string]int{
			fiber.MethodGet:    200,
			fiber.MethodPost:   60,
			fiber.MethodPatch:  60,
			fiber.MethodDelete: 30,
		},
		func(c fiber.Ctx) string {
			return fmt.Sprintf("ip:%s", c.IP())
		},
	)

	return func(c fiber.Ctx) error {
		if handler, ok := limiters[c.Method()]; ok {
			return handler(c)
		}

		return c.Next()
	}
}

// Rate limit berdasarkan user ID untuk protected routes.
func UserRateLimitMiddleware() fiber.Handler {

	limiters := newMethodRateLimiters(
		map[string]int{
			fiber.MethodGet:    100,
			fiber.MethodPost:   30,
			fiber.MethodPatch:  30,
			fiber.MethodDelete: 10,
		},
		func(c fiber.Ctx) string {
			userID, _ := c.Locals("user_id").(uint)

			return fmt.Sprintf("user:%d", userID)
		},
	)

	return func(c fiber.Ctx) error {
		userID, ok := c.Locals("user_id").(uint)

		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusUnauthorized,
				Message: "Unauthorized.",
			})
		}

		_ = userID

		if handler, ok := limiters[c.Method()]; ok {
			return handler(c)
		}

		return c.Next()
	}
}
