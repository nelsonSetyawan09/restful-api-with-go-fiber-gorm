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
		return 0, errors.New("Invalid user ID")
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
		err = query.Count(&total).Error
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to count users",
			})
		}

		// Hitung total halaman
		pagination.SetTotal(total)

		// Ambil data users berdasarkan pagination
		err = query.
			Limit(pagination.Limit).
			Offset(pagination.GetOffset()).
			Order("id ASC").
			Find(&users).Error

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to retrieve users",
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "success get all users",
			"data":    users,
			"meta":    pagination,
		})
	}
}

// GET /api/users/:id
func UserControllerFindByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := parseUserID(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": err.Error(),
			})
		}

		user, err := helpers.FindUserByID(db, userID)

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "User not found",
			})
		}

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Internal server error",
			})
		}

		return c.Status(fiber.StatusOK).JSON(user)
	}
}

// POST /api/users
func UserControllerCreate(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		user := new(req.UserReq)

		// Bind request body
		if err := c.Bind().Body(user); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid request body",
			})
		}

		// Validation
		messages := helpers.ValidateRequest(user)

		if messages != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"errors": messages,
			})
		}

		// Create new user
		newUser := entity.User{
			Name:    user.Name,
			Email:   user.Email,
			Address: user.Address,
			Phone:   user.Phone,
		}

		if err := db.Create(&newUser).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to create user",
			})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "User created successfully",
			"data":    newUser,
		})
	}
}

// PUT /api/users/:id
func UserControllerEdit(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := parseUserID(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": err.Error(),
			})
		}

		// Find existing user
		user, err := helpers.FindUserByID(db, userID)

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "User not found",
			})
		}

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Internal server error",
			})
		}

		// Bind request body
		reqUser := new(req.UserUpdateReq)

		if err := c.Bind().Body(reqUser); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid request body",
			})
		}

		// Validation
		messages := helpers.ValidateRequest(reqUser)

		if messages != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"errors": messages,
			})
		}

		// Prepare update data
		updates := map[string]interface{}{}

		if reqUser.Name != nil && *reqUser.Name != "" {
			updates["name"] = *reqUser.Name
		}

		if reqUser.Email != nil && *reqUser.Email != "" {
			updates["email"] = *reqUser.Email
		}

		if reqUser.Address != nil {
			updates["address"] = *reqUser.Address
		}

		if reqUser.Phone != nil {
			updates["phone"] = *reqUser.Phone
		}

		if len(updates) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "No fields to update",
			})
		}

		// Update user
		result := db.Model(user).Updates(updates)

		if result.Error != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to update user",
			})
		}

		// Retrieve updated user
		if err := db.First(user, userID).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to retrieve updated user",
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "User updated successfully",
			"data":    user,
		})
	}
}

// DELETE /api/users/:id
func UserControllerDeleteByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := parseUserID(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": err.Error(),
			})
		}

		// Delete user
		result := db.Delete(&entity.User{}, userID)

		if result.Error != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete user",
			})
		}

		if result.RowsAffected == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "User not found",
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "User deleted successfully",
		})
	}
}
