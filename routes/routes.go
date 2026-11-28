package routes

import (
	"go-fiber-gorm/controllers"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func NewRoutes(r *fiber.App, db *gorm.DB) {
	r.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	r.Get("/api/users", controllers.UserControllerShow(db))

	r.Post("/api/users/create", controllers.UserControllerCreate(db))

	r.Get("api/users/:id<any>", controllers.UserControllerFindByID(db))

	r.Patch("api/users/:id<any>", controllers.UserControllerEdit(db))

	r.Delete("api/users/:id<any>", controllers.UserControllerDeleteByID(db))
}
