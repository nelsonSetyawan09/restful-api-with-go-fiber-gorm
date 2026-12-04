package controllers

import (
	"errors"

	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/services"

	"github.com/gofiber/fiber/v3"

	apperrors "go-fiber-gorm/errors"
)

// User Controller
type AdminUserController struct {
	Service *services.AdminUserService
}

// Constructor
func NewAdminUserController(service *services.AdminUserService) *AdminUserController {
	return &AdminUserController{
		Service: service,
	}
}

// GET /api/admin/users
func (ctrl *AdminUserController) Show(c fiber.Ctx) error {

	ctx := c.Context()

	// Pagination
	pagination, err := helpers.GetPagination(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	// Get users
	users, total, err := ctrl.Service.GetAll(
		ctx,
		c.Query("search"),
		c.Query("sort_by", "created_at"),
		c.Query("sort_order", "desc"),
		pagination.Limit,
		pagination.GetOffset(),
	)

	if err != nil {
		return helpers.SendInternalError(c, "Failed to retrieve users", err)
	}

	pagination.SetTotal(total)

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Users retrieved successfully",
		Status:  fiber.StatusOK,
		Data:    users,
		Meta:    pagination,
	})
}

// GET /api/admin/users/:id
func (ctrl *AdminUserController) FindByID(c fiber.Ctx) error {

	// Parse user ID
	userID, err := helpers.ParseID(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	// Get user
	user, err := ctrl.Service.GetByID(c.Context(), userID)

	if errors.Is(err, apperrors.ErrUserNotFound) {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusNotFound,
		})
	}

	if err != nil {
		return helpers.SendInternalError(c, "Failed to retrieve user", err)
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "User retrieved successfully",
		Status:  fiber.StatusOK,
		Data:    user,
	})
}

// POST /api/admin/users
func (ctrl *AdminUserController) Create(c fiber.Ctx) error {

	// Bind request body
	user := new(req.UserReq)

	if err := c.Bind().Body(user); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid request body",
			Status:  fiber.StatusBadRequest,
		})
	}

	// Create user
	result, err := ctrl.Service.Create(c.Context(), user)

	if err != nil {

		var validationErr *services.ValidationError

		switch {
		case errors.As(err, &validationErr):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Validation failed",
				Status:  fiber.StatusUnprocessableEntity,
				Errors:  validationErr.Errors,
			})

		case errors.Is(err, apperrors.ErrDuplicateUser):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusConflict,
			})

		default:
			return helpers.SendInternalError(c, "Failed to create user", err)
		}
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "User created successfully",
		Status:  fiber.StatusCreated,
		Data:    result,
	})
}

// PATCH /api/admin/users/:id
func (ctrl *AdminUserController) Edit(c fiber.Ctx) error {

	// Parse user ID
	userID, err := helpers.ParseID(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	// Bind request body
	user := new(req.UserUpdateReq)

	if err := c.Bind().Body(user); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid request body",
			Status:  fiber.StatusBadRequest,
		})
	}

	// Update user
	result, err := ctrl.Service.Update(c.Context(), userID, user)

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
			return helpers.SendInternalError(c, "Failed to update user", err)
		}
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "User updated successfully",
		Status:  fiber.StatusOK,
		Data:    result,
	})
}

// DELETE /api/admin/users/:id
func (ctrl *AdminUserController) DeleteByID(c fiber.Ctx) error {

	// Parse user ID
	userID, err := helpers.ParseID(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	// Get authenticated user ID
	authUserID, ok := c.Locals("user_id").(uint)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	// Delete user
	err = ctrl.Service.Delete(c.Context(), userID, authUserID)

	if err != nil {

		switch {
		case errors.Is(err, services.ErrCannotDeleteSelf):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusForbidden,
			})

		case errors.Is(err, apperrors.ErrUserNotFound):
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusNotFound,
			})

		default:
			return helpers.SendInternalError(c, "Failed to delete user", err)
		}
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "User deleted successfully",
		Status:  fiber.StatusOK,
	})
}
