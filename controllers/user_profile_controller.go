package controllers

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/req"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// Update My Profile
func UserProfileControllerUpdate(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Get authenticated user
		userID, _, ok := helpers.GetAuthInfo(c)
		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusUnauthorized,
				Message: "Unauthorized",
			})
		}

		var request req.UserProfileUpdateReq

		// Bind request body
		if err := c.Bind().Body(&request); err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "Invalid request body",
			})
		}

		updates := map[string]interface{}{}

		// Name
		if request.Name != nil {
			name := strings.TrimSpace(*request.Name)

			if name != "" {
				request.Name = &name
				updates["name"] = name
			}
		}

		// Phone
		if request.Phone != nil {
			phone := strings.TrimSpace(*request.Phone)

			if phone != "" {
				request.Phone = &phone
				updates["phone"] = phone
			}
		}

		// Address
		if request.Address != nil {
			address := strings.TrimSpace(*request.Address)

			if address != "" {
				request.Address = &address
				updates["address"] = address
			}
		}

		// Check empty updates
		if len(updates) == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "No fields to update",
			})
		}

		// Validate request
		if validationErrors := helpers.ValidateRequest(request); validationErrors != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "Validation failed",
				Errors:  validationErrors,
			})
		}

		ctxDB := db.WithContext(c.Context())

		// Check user exists
		user, err := helpers.FindUserByID(ctxDB, userID)

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Status:  fiber.StatusNotFound,
					Message: "User not found",
				})
			}

			return helpers.SendInternalError(c, "Failed to retrieve user:", err)
		}

		// Update profile
		if err := ctxDB.Model(user).Updates(updates).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to update profile:", err)
		}

		// Retrieve updated profile
		user, err = helpers.FindUserByID(ctxDB, userID)

		if err != nil {
			return helpers.SendInternalError(c, "Failed to retrieve updated profile:", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusOK,
			Message: "Profile updated successfully",
			Data: fiber.Map{
				"id":         user.ID,
				"name":       user.Name,
				"email":      user.Email,
				"phone":      user.Phone,
				"address":    user.Address,
				"role":       user.Role,
				"created_at": user.CreatedAt,
				"updated_at": user.UpdatedAt,
			},
		})
	}
}

// Change Password
func UserChangePasswordController(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Get authenticated user
		userID, _, ok := helpers.GetAuthInfo(c)
		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusUnauthorized,
				Message: "Unauthorized",
			})
		}

		var request req.UserChangePasswordReq

		// Bind request body
		if err := c.Bind().Body(&request); err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "Invalid request body",
			})
		}

		// Validate request
		if validationErrors := helpers.ValidateRequest(request); validationErrors != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "Validation failed",
				Errors:  validationErrors,
			})
		}

		ctxDB := db.WithContext(c.Context())

		// Check user exists
		user, err := helpers.FindUserByID(ctxDB, userID)

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Status:  fiber.StatusNotFound,
					Message: "User not found",
				})
			}

			return helpers.SendInternalError(c, "Failed to retrieve user:", err)
		}

		// Verify current password
		if !helpers.CheckPassword(user.Password, request.CurrentPassword) {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "Current password is incorrect",
			})
		}

		// Check new password is different
		if request.CurrentPassword == request.NewPassword {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "New password must be different from current password",
			})
		}

		// Hash new password
		hashedPassword, err := helpers.HashPassword(request.NewPassword)
		if err != nil {
			return helpers.SendInternalError(c, "Failed to process password:", err)
		}

		// Update password
		if err := ctxDB.Model(user).
			Update("password", hashedPassword).Error; err != nil {

			return helpers.SendInternalError(c, "Failed to update password:", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusOK,
			Message: "Password changed successfully",
		})
	}
}
