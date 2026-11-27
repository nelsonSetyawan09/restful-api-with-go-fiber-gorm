package handler

import (
	"go-fiber-gorm/controllers"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func UserHandler(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		return controllers.UserControllerShow(db)(c)
	}
}

func UserHandlerCreate(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		return controllers.UserControllerCreate(db)(c)
	}
}

func UserHandlerFindByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		return controllers.UserControllerFindByID(db)(c)
	}
}
