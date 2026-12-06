package controllers

import (
	"errors"

	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/services"

	"github.com/gofiber/fiber/v3"

	apperrors "go-fiber-gorm/errors"
)

type ProfileController struct {
	Service *services.ProfileService
}

// Constructor
func NewProfileController(
	service *services.ProfileService,
) *ProfileController {
	return &ProfileController{
		Service: service,
	}
}

// PATCH /api/user/profile
// PATCH /api/admin/profile
func (ctrl *ProfileController) Update(c fiber.Ctx) error {

	// Get authenticated user
	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	// Bind request body
	request := new(req.UserProfileUpdateReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid request body",
			Status:  fiber.StatusBadRequest,
		})
	}

	// Update profile
	result, err := ctrl.Service.UpdateProfile(
		c.Context(),
		userID,
		request,
	)

	if err != nil {
		var validationErr *services.ValidationError

		switch {
		case errors.As(err, &validationErr):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Validation failed",
				Status:  fiber.StatusUnprocessableEntity,
				Errors:  validationErr.Errors,
			})

		case errors.Is(err, apperrors.ErrUserNotFound):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusNotFound,
			})

		case errors.Is(err, services.ErrNoFieldsToUpdate):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})

		case errors.Is(err, services.ErrDuplicatePhone):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusConflict,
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
		Message: "Profile updated successfully",
		Status:  fiber.StatusOK,
		Data:    result,
	})
}
