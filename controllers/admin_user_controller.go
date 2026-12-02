package controllers

import (
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// Helper untuk mengambil ID dari URL
func parseUserID(c fiber.Ctx) (uint, error) {
	id := c.Params("id")

	userID, err := strconv.ParseUint(id, 10, 32)
	if err != nil || userID == 0 {
		return 0, errors.New("invalid user ID")
	}

	return uint(userID), nil
}

// GET /api/users
func UserControllerShow(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Ambil pagination dari query parameter
		pagination, err := helpers.GetPagination(c)
		if err != nil {
			return err
		}

		// Ambil search dari query parameter
		search := strings.TrimSpace(c.Query("search"))

		// Query dasar
		query := db.Model(&entity.User{})

		// Terapkan search jika parameter search tidak kosong
		if search != "" {
			keyword := "%" + search + "%"

			query = query.Where(
				"name LIKE ? OR email LIKE ? OR phone LIKE ?",
				keyword,
				keyword,
				keyword,
			)
		}

		var users []entity.User
		var total int64

		// Hitung total users berdasarkan search
		if err := query.Count(&total).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to count users:", err)
		}

		// Hitung total halaman
		pagination.SetTotal(total)

		// Ambil sorting dari query parameter
		sortBy := c.Query("sort_by")
		sortOrder := c.Query("sort_order")

		// Terapkan sorting
		query = helpers.ApplyUserSorting(query, sortBy, sortOrder)

		// Ambil data users berdasarkan pagination
		if err := query.
			Limit(pagination.Limit).
			Offset(pagination.GetOffset()).
			Order("id ASC").
			Find(&users).Error; err != nil {

			return helpers.SendInternalError(c, "Failed to retrieve users:", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Success get all users",
			Status:  fiber.StatusOK,
			Data:    users,
			Meta:    pagination,
		})
	}
}

// GET /api/users/:id
func UserControllerFindByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		userID, err := parseUserID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		user, err := helpers.FindUserByID(db, userID)

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "User not found",
				Status:  fiber.StatusNotFound,
			})
		}

		if err != nil {
			return helpers.SendInternalError(c, "Failed to retrieve user:", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Success get user",
			Status:  fiber.StatusOK,
			Data:    user,
		})
	}
}

// POST /api/users
func UserControllerCreate(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		user := new(req.UserReq)

		// Bind request body
		if err := c.Bind().Body(user); err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid request body",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Normalize input
		user.Name = strings.TrimSpace(user.Name)
		user.Email = strings.ToLower(strings.TrimSpace(user.Email))
		user.Address = strings.TrimSpace(user.Address)
		user.Phone = strings.TrimSpace(user.Phone)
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
			return helpers.SendInternalError(c, "Failed to hash password:", err)
		}

		// Create new user
		newUser := entity.User{
			Name:     user.Name,
			Email:    user.Email,
			Phone:    user.Phone,
			Address:  user.Address,
			Password: hashedPassword,
			Role:     user.Role,
		}

		if err := db.Create(&newUser).Error; err != nil {

			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Email or phone number already exists",
					Status:  fiber.StatusConflict,
				})
			}

			return helpers.SendInternalError(c, "Failed to create user:", err)
		}

		// Return safe user data
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "User created successfully",
			Status:  fiber.StatusCreated,
			Data: fiber.Map{
				"id":         newUser.ID,
				"name":       newUser.Name,
				"email":      newUser.Email,
				"phone":      newUser.Phone,
				"address":    newUser.Address,
				"role":       newUser.Role,
				"created_at": newUser.CreatedAt,
			},
		})
	}
}

// PUT /api/users/:id
func UserControllerEdit(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		userID, err := parseUserID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		// Find existing user
		user, err := helpers.FindUserByID(db, userID)

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "User not found",
				Status:  fiber.StatusNotFound,
			})
		}

		if err != nil {
			return helpers.SendInternalError(c, "Failed to retrieve user:", err)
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
			name := strings.TrimSpace(*reqUser.Name)
			reqUser.Name = &name
		}

		if reqUser.Address != nil {
			address := strings.TrimSpace(*reqUser.Address)
			reqUser.Address = &address
		}

		if reqUser.Phone != nil {
			phone := strings.TrimSpace(*reqUser.Phone)
			reqUser.Phone = &phone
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

		// Prepare update data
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

		if len(updates) == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "No fields to update",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Update user
		result := db.Model(user).Updates(updates)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Phone already exists",
					Status:  fiber.StatusConflict,
				})
			}

			return helpers.SendInternalError(c, "Failed to update user:", result.Error)
		}

		// Retrieve updated user
		if err := db.First(user, userID).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to retrieve updated user:", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "User updated successfully",
			Status:  fiber.StatusOK,
			Data:    user,
		})
	}
}

// DELETE /api/users/:id
func UserControllerDeleteByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		userID, err := parseUserID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		// Delete user (soft delete)
		result := db.Delete(&entity.User{}, userID)

		if result.Error != nil {
			return helpers.SendInternalError(c, "Failed to delete user:", result.Error)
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
