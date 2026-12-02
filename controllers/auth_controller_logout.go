package controllers

import (
	"go-fiber-gorm/helpers"

	"github.com/gofiber/fiber/v3"
)

func LogoutController(c fiber.Ctx) error {
	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Logout successful",
		Status:  fiber.StatusOK,
	})
}
