package controllers

import (
	"errors"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

var validate = validator.New()

func UserControllerShow(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		var users []entity.User

		err := db.Find(&users).Error
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to retrieve users",
			})
		}

		return c.JSON(fiber.Map{
			"data": users,
		})
	}
}

func UserControllerCreate(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		user := new(req.UserReq)

		if err := c.Bind().Body(user); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Validation
		if err := validate.Struct(user); err != nil {
			var validationErrors validator.ValidationErrors

			if errors.As(err, &validationErrors) {
				messages := make(map[string]string)

				for _, field := range validationErrors {
					switch field.Tag() {
					case "required":
						messages[field.Field()] = field.Field() + " is required"
					case "email":
						messages[field.Field()] = "Invalid email format"
					case "min":
						messages[field.Field()] = field.Field() + " is too short"
					case "max":
						messages[field.Field()] = field.Field() + " is too long"
					}
				}

				return c.Status(400).JSON(fiber.Map{
					"errors": messages,
				})
			}

			return c.Status(400).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		newUser := entity.User{
			Name:    user.Name,
			Email:   user.Email,
			Address: user.Address,
			Phone:   user.Phone,
		}

		if err := db.Create(&newUser).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(201).JSON(fiber.Map{
			"message": "User created successfully",
			"data":    newUser,
		})
	}
}

func UserControllerFindByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Ambil ID dari URL
		id := c.Params("id")

		// Konversi ID menjadi uint
		userID, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid user ID",
			})
		}

		var user entity.User

		// Cari user berdasarkan ID
		result := db.First(&user, userID)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{
				"message": "User not found",
			})
		}

		if result.Error != nil {
			return c.Status(500).JSON(fiber.Map{
				"message": "Internal server error",
			})
		}

		return c.Status(200).JSON(user)
	}
}

func UserControllerEdit(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Ambil ID dari URL
		id := c.Params("id")

		// Konversi ID menjadi uint
		userID, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid user ID",
			})
		}

		var user entity.User

		// Cari user berdasarkan ID
		result := db.First(&user, userID)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{
				"message": "User not found",
			})
		}

		if result.Error != nil {
			return c.Status(500).JSON(fiber.Map{
				"message": "Internal server error",
			})
		}

		// Ambil data dari request body
		reqUser := &req.UserReq{}

		if err := c.Bind().Body(reqUser); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": err.Error(),
			})
		}

		// Jalankan validasi
		if err := validate.Struct(reqUser); err != nil {
			var validationErrors validator.ValidationErrors

			if errors.As(err, &validationErrors) {
				messages := make(map[string]string)

				for _, field := range validationErrors {
					switch field.Tag() {
					case "required":
						messages[field.Field()] = field.Field() + " is required"
					case "email":
						messages[field.Field()] = "Invalid email format"
					case "min":
						messages[field.Field()] = field.Field() + " is too short"
					case "max":
						messages[field.Field()] = field.Field() + " is too long"
					}
				}

				return c.Status(400).JSON(fiber.Map{
					"errors": messages,
				})
			}

			return c.Status(400).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// edit user
		updates := map[string]interface{}{
			"name":    reqUser.Name,
			"email":   reqUser.Email,
			"address": reqUser.Address,
			"phone":   reqUser.Phone,
		}

		result = db.Model(&user).Updates(updates)

		if result.Error != nil {
			return c.Status(500).JSON(fiber.Map{
				"message": "Failed to update user",
			})
		}

		return c.Status(200).JSON(fiber.Map{
			"message": "User updated successfully",
			"data":    updates,
		})
	}
}
