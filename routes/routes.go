package routes

import (
	"go-fiber-gorm/handler"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func NewRoutes(r *fiber.App, db *gorm.DB) {
	r.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	r.Get("/api/users", handler.UserHandler(db))

	r.Post("/api/user", handler.UserHandlerCreate(db))

	r.Get("api/user/:id<any>", handler.UserHandlerFindByID(db))
}
