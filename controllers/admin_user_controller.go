package controllers

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/models/resp"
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

		// Get user ID from JWT middleware
		// Sesuaikan dengan mekanisme penyimpanan UserID di middleware kamu.
		userID := c.Locals("user_id").(uint)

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
			reqUser.Name = &value
		}

		if reqUser.Address != nil {
			value := strings.TrimSpace(*reqUser.Address)
			reqUser.Address = &value
		}

		if reqUser.Phone != nil {
			value := strings.TrimSpace(*reqUser.Phone)
			reqUser.Phone = &value
		}

		// Prepare updates
		updates := map[string]interface{}{}

		if reqUser.Name != nil && *reqUser.Name != "" {
			updates["name"] = *reqUser.Name
		}

		if reqUser.Address != nil && *reqUser.Address != "" {
			updates["address"] = *reqUser.Address
		}

		if reqUser.Phone != nil && *reqUser.Phone != "" {
			updates["phone"] = *reqUser.Phone
		}

		// Check empty updates
		if len(updates) == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "No fields to update",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Validate only fields that will be updated
		validationData := req.UserUpdateReq{}

		if value, ok := updates["name"]; ok {
			v := value.(string)
			validationData.Name = &v
		}

		if value, ok := updates["address"]; ok {
			v := value.(string)
			validationData.Address = &v
		}

		if value, ok := updates["phone"]; ok {
			v := value.(string)
			validationData.Phone = &v
		}

		messages := helpers.ValidateRequest(validationData)

		if messages != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Validation failed",
				Status:  fiber.StatusUnprocessableEntity,
				Errors:  messages,
			})
		}

		// Update user
		result := ctxDB.Model(&entity.User{}).
			Where("id = ?", userID).
			Updates(updates)

		if result.Error != nil {

			if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Phone number already exists",
					Status:  fiber.StatusConflict,
				})
			}

			return helpers.SendInternalError(c, "Failed to update user", result.Error)
		}

		if result.RowsAffected == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "User not found",
				Status:  fiber.StatusNotFound,
			})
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

		// Parse ID
		userID, err := helpers.ParseID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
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
