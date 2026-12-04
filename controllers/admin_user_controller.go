package controllers

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/models/resp"
	"log"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// GET /api/admin/users
func UserControllerShow(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		ctxDB := db.WithContext(c.Context())

		// Pagination
		pagination, err := helpers.GetPagination(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		// Base query
		query := ctxDB.Model(&entity.User{})

		// Search
		search := strings.TrimSpace(c.Query("search"))

		if search != "" {
			keyword := "%" + search + "%"

			query = query.Where(
				"name LIKE ? OR email LIKE ? OR phone LIKE ?",
				keyword,
				keyword,
				keyword,
			)
		}

		// Count total users
		var total int64

		if err := query.Count(&total).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to count users", err)
		}

		pagination.SetTotal(total)

		// Sorting
		query = helpers.ApplySorting(
			query,
			c.Query("sort_by", "created_at"),
			c.Query("sort_order", "desc"),
			[]string{
				"name",
				"email",
				"phone",
				"created_at",
				"updated_at",
			},
		)

		// Retrieve users
		var users []resp.UserResponse

		if err := query.
			Select(
				"id",
				"name",
				"email",
				"phone",
				"address",
				"role",
				"created_at",
			).
			Limit(pagination.Limit).
			Offset(pagination.GetOffset()).
			Find(&users).Error; err != nil {

			return helpers.SendInternalError(c, "Failed to retrieve users", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Users retrieved successfully",
			Status:  fiber.StatusOK,
			Data:    users,
			Meta:    pagination,
		})
	}
}

// GET /api/admin/users/:id
func UserControllerFindByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		ctxDB := db.WithContext(c.Context())

		// Parse ID
		userID, err := helpers.ParseID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		// Retrieve user
		var user resp.UserResponse

		err = ctxDB.
			Model(&entity.User{}).
			Select(
				"id",
				"name",
				"email",
				"phone",
				"address",
				"role",
				"created_at",
			).
			First(&user, userID).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "User not found",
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
}

// POST /api/admin/users
func UserControllerCreate(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		ctxDB := db.WithContext(c.Context())

		// Bind request body
		user := new(req.UserReq)

		if err := c.Bind().Body(user); err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid request body",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Normalize input
		user.Name = strings.TrimSpace(user.Name)
		user.Email = strings.ToLower(strings.TrimSpace(user.Email))
		user.Phone = strings.TrimSpace(user.Phone)
		user.Address = strings.TrimSpace(user.Address)
		user.Role = strings.ToLower(strings.TrimSpace(user.Role))

		// Validation
		messages := helpers.ValidateRequest(user)

		if messages != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Validation failed",
				Status:  fiber.StatusUnprocessableEntity,
				Errors:  messages,
			})
		}

		// Hash password
		hashedPassword, err := helpers.HashPassword(user.Password)
		if err != nil {
			return helpers.SendInternalError(c, "Failed to hash password", err)
		}

		// Create user entity
		newUser := entity.User{
			Name:     user.Name,
			Email:    user.Email,
			Phone:    user.Phone,
			Address:  user.Address,
			Password: hashedPassword,
			Role:     user.Role,
		}

		// Save to database
		if err := ctxDB.Create(&newUser).Error; err != nil {

			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Email or phone number already exists",
					Status:  fiber.StatusConflict,
				})
			}

			return helpers.SendInternalError(c, "Failed to create user", err)
		}

		// Return safe response
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "User created successfully",
			Status:  fiber.StatusCreated,
			Data: resp.UserResponse{
				ID:        newUser.ID,
				Name:      newUser.Name,
				Email:     newUser.Email,
				Phone:     &newUser.Phone,
				Address:   newUser.Address,
				Role:      newUser.Role,
				CreatedAt: newUser.CreatedAt,
			},
		})
	}
}

// PATCH /api/admin/users/:id
func UserControllerEdit(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		ctxDB := db.WithContext(c.Context())

		// Parse ID from URL
		userID, err := helpers.ParseID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		// Check user exists
		var user entity.User

		if err := ctxDB.First(&user, userID).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "User not found",
					Status:  fiber.StatusNotFound,
				})
			}

			return helpers.SendInternalError(c, "Failed to retrieve user", err)
		}

		// Bind request body
		reqUser := new(req.UserUpdateReq)

		if err := c.Bind().Body(reqUser); err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid request body",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Normalize input
		if reqUser.Name != nil {
			value := strings.TrimSpace(*reqUser.Name)

			if value == "" {
				reqUser.Name = nil
			} else {
				reqUser.Name = &value
			}
		}

		if reqUser.Address != nil {
			value := strings.TrimSpace(*reqUser.Address)

			if value == "" {
				reqUser.Address = nil
			} else {
				reqUser.Address = &value
			}
		}

		if reqUser.Phone != nil {
			value := strings.TrimSpace(*reqUser.Phone)

			if value == "" {
				reqUser.Phone = nil
			} else {
				reqUser.Phone = &value
			}
		}

		// Check empty updates
		if reqUser.Name == nil &&
			reqUser.Address == nil &&
			reqUser.Phone == nil {

			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "No fields to update",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Validation
		messages := helpers.ValidateRequest(reqUser)

		if messages != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Validation failed",
				Status:  fiber.StatusUnprocessableEntity,
				Errors:  messages,
			})
		}

		// Prepare updates
		updates := map[string]interface{}{}

		if reqUser.Name != nil {
			updates["name"] = *reqUser.Name
		}

		if reqUser.Address != nil {
			updates["address"] = *reqUser.Address
		}

		if reqUser.Phone != nil {
			updates["phone"] = *reqUser.Phone
		}

		// Update user
		if err := ctxDB.Model(&user).Updates(updates).Error; err != nil {

			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Phone number already exists",
					Status:  fiber.StatusConflict,
				})
			}

			return helpers.SendInternalError(c, "Failed to update user", err)
		}

		// Retrieve updated user
		var updatedUser resp.UserResponse

		if err := ctxDB.
			Model(&entity.User{}).
			Select(
				"id",
				"name",
				"email",
				"phone",
				"address",
				"role",
				"created_at",
			).
			First(&updatedUser, userID).Error; err != nil {

			return helpers.SendInternalError(c, "Failed to retrieve updated user", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "User updated successfully",
			Status:  fiber.StatusOK,
			Data:    updatedUser,
		})
	}
}

// DELETE /api/admin/users/:id
func UserControllerDeleteByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		ctxDB := db.WithContext(c.Context())

		log.Println("Received request to delete user", c)
		// Parse ID
		userID, err := helpers.ParseID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}
		log.Println("Deleting user with ID:", userID)
		// Get authenticated user ID
		authUserID, ok := c.Locals("user_id").(uint)

		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Prevent admin from deleting themselves
		if authUserID == userID {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "You cannot delete your own account",
				Status:  fiber.StatusForbidden,
			})
		}

		// Soft delete user
		result := ctxDB.Delete(&entity.User{}, userID)

		if result.Error != nil {
			return helpers.SendInternalError(c, "Failed to delete user", result.Error)
		}

		if result.RowsAffected == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "User not found",
				Status:  fiber.StatusNotFound,
			})
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "User deleted successfully",
			Status:  fiber.StatusOK,
		})
	}
}
