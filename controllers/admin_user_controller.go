package controllers

import (
	"errors"
	"strings"

	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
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
func (ctrl *AdminUserController) GetAllUsers(c fiber.Ctx) error {
	return ctrl.getAllByRole(c, "user")
}

// GET /api/admin/admins
func (ctrl *AdminUserController) GetAllAdmins(c fiber.Ctx) error {
	return ctrl.getAllByRole(c, "admin")
}

// Get all users by role
func (ctrl *AdminUserController) getAllByRole(
	c fiber.Ctx,
	role string,
) error {

	ctx := c.Context()

	// Pagination
	pagination, err := helpers.GetPagination(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	// Filter status (opsional)
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))

	if status != "" && !entity.IsValidUserStatus(status) {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "status must be one of: active inactive pending",
			Status:  fiber.StatusBadRequest,
		})
	}

	// Get users
	users, total, err := ctrl.Service.GetAll(
		ctx,
		role,
		c.Query("search"),
		c.Query("sort_by", "created_at"),
		c.Query("sort_order", "desc"),
		status,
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
	publicID, err := helpers.ParsePublicID(c, "id")

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	userID, err := ctrl.Service.ResolveUserID(c.Context(), publicID)

	if errors.Is(err, apperrors.ErrUserNotFound) {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusNotFound,
		})
	}

	if err != nil {
		return helpers.SendInternalError(c, "Failed to retrieve user", err)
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

// DELETE /api/admin/users/:id
func (ctrl *AdminUserController) DeleteByID(c fiber.Ctx) error {

	// Parse user ID
	publicID, err := helpers.ParsePublicID(c, "id")

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	userID, err := ctrl.Service.ResolveUserID(c.Context(), publicID)

	if errors.Is(err, apperrors.ErrUserNotFound) {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusNotFound,
		})
	}

	if err != nil {
		return helpers.SendInternalError(c, "Failed to retrieve user", err)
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
