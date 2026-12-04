package controllers

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/services"

	"github.com/gofiber/fiber/v3"

	apperrors "go-fiber-gorm/errors"
)

type UserProfileController struct {
	Service *services.UserProfileService
}

// Constructor
func NewUserProfileController(
	service *services.UserProfileService,
) *UserProfileController {
	return &UserProfileController{
		Service: service,
	}
}

// Update My Profile
func (ctrl *UserProfileController) UpdateProfile(c fiber.Ctx) error {

	// Get authenticated user
	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnauthorized,
			Message: "Unauthorized",
		})
	}

	// Bind request body
	request := new(req.UserProfileUpdateReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	// Update profile
	user, err := ctrl.Service.UpdateProfile(
		c.Context(),
		userID,
		request,
	)

	if err != nil {

		var validationErr *services.ValidationError

		switch {
		case errors.As(err, &validationErr):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: "Validation failed",
				Errors:  validationErr.Errors,
			})

		case errors.Is(err, apperrors.ErrUserNotFound):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusNotFound,
				Message: err.Error(),
			})

		case errors.Is(err, services.ErrNoFieldsToUpdate):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: err.Error(),
			})

		case errors.Is(err, services.ErrDuplicatePhone):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusConflict,
				Message: err.Error(),
			})

		default:
			return helpers.SendInternalError(
				c,
				"Failed to update profile",
				err,
			)
		}
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusOK,
		Message: "Profile updated successfully",
		Data:    user,
	})
}

// Change Password
func (ctrl *UserProfileController) ChangePassword(c fiber.Ctx) error {

	// Get authenticated user
	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnauthorized,
			Message: "Unauthorized",
		})
	}

	// Bind request body
	request := new(req.UserChangePasswordReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	// Validate request
	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "Validation failed",
			Errors:  messages,
		})
	}

	// Change password
	err := ctrl.Service.ChangePassword(
		c.Context(),
		userID,
		request,
	)

	if err != nil {

		switch {
		case errors.Is(err, apperrors.ErrUserNotFound):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusNotFound,
				Message: err.Error(),
			})

		case errors.Is(err, services.ErrInvalidCurrentPassword):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: err.Error(),
			})

		case errors.Is(err, services.ErrSamePassword):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusBadRequest,
				Message: err.Error(),
			})

		default:
			return helpers.SendInternalError(
				c,
				"Failed to change password",
				err,
			)
		}
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusOK,
		Message: "Password changed successfully",
	})
}
