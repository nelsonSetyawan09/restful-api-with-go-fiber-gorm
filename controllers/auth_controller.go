package controllers

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"log"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// REGISTER
func RegisterController(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		var request req.RegisterReq

		// Bind request body
		if err := c.Bind().Body(&request); err != nil {
			log.Println("Error binding request body:", err)
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "Invalid request body",
			})
		}

		// Normalize input
		request.Name = strings.TrimSpace(request.Name)
		request.Email = strings.ToLower(strings.TrimSpace(request.Email))
		request.Address = strings.TrimSpace(request.Address)
		request.Phone = strings.TrimSpace(request.Phone)

		// Validate request
		if validationErrors := helpers.ValidateRequest(request); validationErrors != nil {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"success": false,
				"message": "Validation failed",
				"errors":  validationErrors,
			})
		}

		// Hash password
		hashedPassword, err := helpers.HashPassword(request.Password)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Failed to hash password",
			})
		}

		// Create user
		user := entity.User{
			Name:     request.Name,
			Email:    request.Email,
			Phone:    request.Phone,
			Address:  request.Address,
			Password: hashedPassword,
			Role:     "user",
		}

		if err := db.Create(&user).Error; err != nil {

			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{
					"success": false,
					"message": "Email or phone number already registered",
				})
			}

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Failed to register user",
			})
		}

		// Return safe user data
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"message": "Registration successful",
			"data": fiber.Map{
				"id":         user.ID,
				"name":       user.Name,
				"email":      user.Email,
				"phone":      user.Phone,
				"role":       user.Role,
				"created_at": user.CreatedAt,
			},
		})
	}
}

// LOGIN
func LoginController(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		var request req.LoginReq

		// Bind request body
		if err := c.Bind().Body(&request); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "Invalid request body",
			})
		}

		// Normalize input
		request.Email = strings.ToLower(strings.TrimSpace(request.Email))

		// Validate request
		if validationErrors := helpers.ValidateRequest(request); validationErrors != nil {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"success": false,
				"message": "Validation failed",
				"errors":  validationErrors,
			})
		}

		// Find user by email
		var user entity.User

		err := db.Where("email = ?", request.Email).First(&user).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Invalid email or password",
			})
		}

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Failed to retrieve user",
			})
		}

		// Check password
		if !helpers.CheckPassword(request.Password, user.Password) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Invalid email or password",
			})
		}

		// Generate JWT
		token, err := helpers.GenerateJWT(user)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Failed to generate token",
			})
		}

		// Return safe user data
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "Login successful",
			"data": fiber.Map{
				"token": token,
				"user": fiber.Map{
					"id":    user.ID,
					"name":  user.Name,
					"email": user.Email,
					"phone": user.Phone,
					"role":  user.Role,
				},
			},
		})
	}
}

func LogoutController(c fiber.Ctx) error {
	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Logout successful",
		Status:  fiber.StatusOK,
	})
}

// ME
func MeController(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Get authenticated user ID
		userID, _, ok := helpers.GetAuthInfo(c)

		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Find user
		var user entity.User

		ctxDB := db.WithContext(c.Context())

		if err := ctxDB.First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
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

		// Return safe user data
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "User retrieved successfully",
			Status:  fiber.StatusOK,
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
