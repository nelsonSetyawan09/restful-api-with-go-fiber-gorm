package controllers

import (
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// ME
func MeController(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Ambil user ID dari AuthMiddleware
		userID, ok := c.Locals("user_id").(uint)

		if !ok || userID == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Ambil user dari database
		var user entity.User

		if err := db.First(&user, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "User not found",
					Status:  fiber.StatusUnauthorized,
				})
			}

			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Failed to retrieve user",
				Status:  fiber.StatusInternalServerError,
			})
		}

		// Return user data
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "User retrieved successfully",
			Status:  fiber.StatusOK,
			Data:    user,
		})
	}
}
