package routes

import "github.com/gofiber/fiber/v3"

func NewRoutes(r *fiber.App) {
	r.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	r.Get("/api/users/:id<int>", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"id": c.Params("id"), "name": "Alice"})
	})
}
