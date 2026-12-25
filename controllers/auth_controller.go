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
			"id":         user.PublicID,
			"name":       user.Name,
			"email":      user.Email,
			"phone":      user.Phone,
			"role":       user.Role,
			"status":     user.Status,
			"created_at": user.CreatedAt,
			"updated_at": user.UpdatedAt,
		},
	})
}

// LOGIN
func (ctrl *AuthController) Login(c fiber.Ctx) error {

	request := new(req.LoginReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	request.Email = strings.ToLower(strings.TrimSpace(request.Email))

	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnprocessableEntity,
			Message: "Validation failed",
		})
	}

	accessToken, refreshToken, user, err := ctrl.Service.Login(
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

	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusOK,
		Message: "Login successful",
		Data: fiber.Map{
			"access_token":       accessToken,
			"refresh_token":      refreshToken,
			"token_type":         helpers.GetTokenType(),
			"expires_in":         int(helpers.GetAccessTokenDuration().Seconds()),
			"refresh_expires_in": int(helpers.GetRefreshTokenDuration().Seconds()),
			"user": fiber.Map{
				"id":         user.PublicID,
				"name":       user.Name,
				"email":      user.Email,
				"phone":      user.Phone,
				"role":       user.Role,
				"status":     user.Status,
				"created_at": user.CreatedAt,
				"updated_at": user.UpdatedAt,
			},
		},
	})
}

// LOGOUT
func (ctrl *AuthController) Logout(c fiber.Ctx) error {

	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnauthorized,
			Message: "Unauthorized upppS",
		})
	}

	err := ctrl.Service.Logout(
		c.Context(),
		userID,
	)

	if err != nil {
		return helpers.SendInternalError(
			c,
			"Failed to logout",
			err,
		)
	}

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
			Message: "Unauthorized wkwkwk",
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
			"id":         user.PublicID,
			"name":       user.Name,
			"email":      user.Email,
			"phone":      user.Phone,
			"address":    user.Address,
			"role":       user.Role,
			"status":     user.Status,
			"created_at": user.CreatedAt,
			"updated_at": user.UpdatedAt,
		},
	})
}

// REFRESH TOKEN
func (ctrl *AuthController) RefreshToken(c fiber.Ctx) error {
	request := new(req.RefreshTokenReq)

	if err := c.Bind().Body(request); err != nil {

		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Status:  fiber.StatusUnprocessableEntity,
			Message: "Validation failed",
		})
	}

	accessToken, refreshToken, err := ctrl.Service.RefreshToken(
		c.Context(),
		request.RefreshToken,
	)

	if err != nil {
		if errors.Is(err, services.ErrInvalidRefreshToken) {
			return helpers.SendResponse(c, helpers.APIResponse{
				Status:  fiber.StatusUnauthorized,
				Message: err.Error(),
			})
		}

		return helpers.SendInternalError(
			c,
			"Failed to refresh token",
			err,
		)
	}
	return helpers.SendResponse(c, helpers.APIResponse{
		Status:  fiber.StatusOK,
		Message: "Token refreshed successfully",
		Data: fiber.Map{
			"access_token":       accessToken,
			"refresh_token":      refreshToken,
			"token_type":         helpers.GetTokenType(),
			"expires_in":         int(helpers.GetAccessTokenDuration().Seconds()),
			"refresh_expires_in": int(helpers.GetRefreshTokenDuration().Seconds()),
		},
	})
}
