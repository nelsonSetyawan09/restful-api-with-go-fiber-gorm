package controllers

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/services"
	"strings"

	"github.com/gofiber/fiber/v3"

	apperrors "go-fiber-gorm/errors"
)

// Auth Service Interface
// type authService interface {
// 	Register(ctx context.Context, request *req.RegisterReq) (*entity.User, error)
// 	Login(ctx context.Context, request *req.LoginReq) (*entity.User, string, error)
// 	Me(ctx context.Context, userID uint) (*entity.User, error)
// }

type AuthController struct {
	Service *services.AuthService
}

// Constructor
func NewAuthController(service *services.AuthService) *AuthController {
	return &AuthController{
		Service: service,
	}
}

// REGISTER
func (ctrl *AuthController) Register(c fiber.Ctx) error {

	// Bind request body
	request := new(req.RegisterReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	// Normalize input
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.Address = strings.TrimSpace(request.Address)
	request.Phone = strings.TrimSpace(request.Phone)

	// Validate request
	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnprocessableEntity,
			Message: "Validation failed",
			Errors:  messages,
		})
	}

	// Register user
	user, err := ctrl.Service.Register(
		c.Context(),
		request,
	)

	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrDuplicateUser):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusConflict,
				Message: err.Error(),
			})

		default:
			return helpers.SendInternalError(
				c,
				"Failed to register user",
				err,
			)
		}
	}

	// Return safe user data
	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusCreated,
		Message: "Registration successful",
		Data: fiber.Map{
			"id":         user.ID,
			"name":       user.Name,
			"email":      user.Email,
			"phone":      user.Phone,
			"role":       user.Role,
			"created_at": user.CreatedAt,
		},
	})
}

// LOGIN
func (ctrl *AuthController) Login(c fiber.Ctx) error {

	// Bind request body
	request := new(req.LoginReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	// Normalize input
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))

	// Validate request
	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnprocessableEntity,
			Message: "Validation failed",
			Errors:  messages,
		})
	}

	// Login
	token, user, err := ctrl.Service.Login(
		c.Context(),
		request,
	)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidCredentials):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusUnauthorized,
				Message: err.Error(),
			})

		default:
			return helpers.SendInternalError(
				c,
				"Failed to login",
				err,
			)
		}
	}

	// Return safe user data
	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusOK,
		Message: "Login successful",
		Data: fiber.Map{
			"token": token,
			"user": fiber.Map{
				"id":         user.ID,
				"name":       user.Name,
				"email":      user.Email,
				"phone":      user.Phone,
				"role":       user.Role,
				"created_at": user.CreatedAt,
				"updated_at": user.UpdatedAt,
			},
		},
	})
}

// LOGOUT
func (ctrl *AuthController) Logout(c fiber.Ctx) error {

	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusOK,
		Message: "Logout successful",
	})
}

// ME
func (ctrl *AuthController) Me(c fiber.Ctx) error {

	// Get authenticated user ID
	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnauthorized,
			Message: "Unauthorized",
		})
	}

	// Get authenticated user
	user, err := ctrl.Service.Me(
		c.Context(),
		userID,
	)

	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrUserNotFound):
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusUnauthorized,
				Message: err.Error(),
			})

		default:
			return helpers.SendInternalError(
				c,
				"Failed to retrieve user",
				err,
			)
		}
	}

	// Return safe user data
	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusOK,
		Message: "User retrieved successfully",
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
