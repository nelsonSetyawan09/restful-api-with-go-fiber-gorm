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

// Get authenticated user information
func getAuthInfo(c fiber.Ctx) (uint, string, bool) {
	userID, ok := c.Locals("user_id").(uint)
	if !ok || userID == 0 {
		return 0, "", false
	}

	role, ok := c.Locals("role").(string)
	if !ok {
		return 0, "", false
	}

	return userID, role, true
}

// Admin: Get Products By User
func ProductControllerAdminShowByUser(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		// Check authenticated user and role
		_, role, ok := getAuthInfo(c)
		if !ok || role != "admin" {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		// Get user ID from URL
		userID, err := strconv.ParseUint(c.Params("userId"), 10, 64)
		if err != nil || userID == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid user ID",
				Status:  fiber.StatusBadRequest,
			})
		}

		query := db.WithContext(c.Context()).
			Model(&entity.Product{}).
			Where("user_id = ?", userID)

		// Pagination
		pagination, err := helpers.GetPagination(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		// Search by name
		search := strings.TrimSpace(c.Query("search"))
		if search != "" {
			query = query.Where("name LIKE ?", "%"+search+"%")
		}

		// Filter created_at
		query, err = helpers.ApplyDateFilter(
			query,
			"created_at",
			c.Query("created_from"),
			c.Query("created_to"),
		)

		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid date format. Use YYYY-MM-DD",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Sorting
		query = helpers.ApplySorting(
			query,
			c.Query("sort_by", "created_at"),
			c.Query("sort_order", "desc"),
			[]string{"name", "price", "stock", "created_at", "updated_at"},
		)

		// Count total products
		var total int64

		if err := query.Count(&total).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to count products", err)
		}

		pagination.SetTotal(total)

		// Apply pagination
		var products []entity.Product

		if err := query.
			Offset(pagination.GetOffset()).
			Limit(pagination.Limit).
			Find(&products).Error; err != nil {

			return helpers.SendInternalError(c, "Failed to retrieve products", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Products retrieved successfully",
			Status:  fiber.StatusOK,
			Data:    products,
			Meta:    pagination,
		})
	}
}

// Get All Products (Authenticated User)
func ProductControllerShow(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {

		userID, _, ok := getAuthInfo(c)
		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		query := db.WithContext(c.Context()).
			Model(&entity.Product{}).
			Where("user_id = ?", userID)

		// Pagination
		pagination, err := helpers.GetPagination(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusBadRequest,
			})
		}

		// Search by name
		search := strings.TrimSpace(c.Query("search"))
		if search != "" {
			query = query.Where("name LIKE ?", "%"+search+"%")
		}

		// Filter created_at
		query, err = helpers.ApplyDateFilter(
			query,
			"created_at",
			c.Query("created_from"),
			c.Query("created_to"),
		)

		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid date format. Use YYYY-MM-DD",
				Status:  fiber.StatusBadRequest,
			})
		}

		// Sorting
		query = helpers.ApplySorting(
			query,
			c.Query("sort_by", "created_at"),
			c.Query("sort_order", "desc"),
			[]string{"name", "price", "stock", "created_at", "updated_at"},
		)

		// Count total products
		var total int64

		if err := query.Count(&total).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to count products", err)
		}

		pagination.SetTotal(total)

		// Apply pagination
		var products []entity.Product

		if err := query.
			Offset(pagination.GetOffset()).
			Limit(pagination.Limit).
			Find(&products).Error; err != nil {

			return helpers.SendInternalError(c, "Failed to retrieve products", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Products retrieved successfully",
			Status:  fiber.StatusOK,
			Data:    products,
			Meta:    pagination,
		})
	}
}

// Get Product By ID
func ProductControllerShowByID(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, role, ok := getAuthInfo(c)
		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		id, err := helpers.ParseID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid product ID",
				Status:  fiber.StatusBadRequest,
			})
		}

		var product entity.Product

		query := db.WithContext(c.Context())

		// Admin can view all products
		// User can only view their own product
		if role != "admin" {
			query = query.Where("user_id = ?", userID)
		}

		if err := query.First(&product, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Product not found",
					Status:  fiber.StatusNotFound,
				})
			}

			return helpers.SendInternalError(c, "Failed to retrieve product", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Product retrieved successfully",
			Status:  fiber.StatusOK,
			Data:    product,
		})
	}
}

// Create Product
func ProductControllerCreate(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, _, ok := getAuthInfo(c)
		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		var request req.ProductReq

		if err := c.Bind().Body(&request); err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid request body",
				Status:  fiber.StatusBadRequest,
			})
		}

		request.Name = strings.TrimSpace(request.Name)

		if request.Name == "" || request.Price <= 0 || request.Stock < 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid product data",
				Status:  fiber.StatusBadRequest,
			})
		}

		product := entity.Product{
			UserID:      userID,
			Name:        request.Name,
			Description: request.Description,
			Price:       request.Price,
			Stock:       request.Stock,
			ImageURL:    request.ImageURL,
		}

		if err := db.WithContext(c.Context()).Create(&product).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to create product", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Product created successfully",
			Status:  fiber.StatusCreated,
			Data:    product,
		})
	}
}

// Update Product
func ProductControllerEdit(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, _, ok := getAuthInfo(c)
		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		id, err := helpers.ParseID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid product ID",
				Status:  fiber.StatusBadRequest,
			})
		}

		var product entity.Product

		// Only the owner can update their product
		if err := db.WithContext(c.Context()).
			Where("user_id = ?", userID).
			First(&product, id).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Product not found",
					Status:  fiber.StatusNotFound,
				})
			}

			return helpers.SendInternalError(c, "Failed to retrieve product", err)
		}

		var request req.ProductUpdateReq

		if err := c.Bind().Body(&request); err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid request body",
				Status:  fiber.StatusBadRequest,
			})
		}

		updates := map[string]interface{}{}

		if request.Name != nil {
			name := strings.TrimSpace(*request.Name)

			if name == "" {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Product name cannot be empty",
					Status:  fiber.StatusBadRequest,
				})
			}

			updates["name"] = name
		}

		if request.Description != nil {
			updates["description"] = *request.Description
		}

		if request.Price != nil {
			if *request.Price <= 0 {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Price must be greater than zero",
					Status:  fiber.StatusBadRequest,
				})
			}

			updates["price"] = *request.Price
		}

		if request.Stock != nil {
			if *request.Stock < 0 {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Stock cannot be negative",
					Status:  fiber.StatusBadRequest,
				})
			}

			updates["stock"] = *request.Stock
		}

		if request.ImageURL != nil {
			updates["image_url"] = *request.ImageURL
		}

		if len(updates) == 0 {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "No fields to update",
				Status:  fiber.StatusBadRequest,
			})
		}

		// user_id is deliberately excluded from updates
		if err := db.WithContext(c.Context()).
			Model(&product).
			Updates(updates).Error; err != nil {

			return helpers.SendInternalError(c, "Failed to update product", err)
		}

		if err := db.WithContext(c.Context()).First(&product, id).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to retrieve updated product", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Product updated successfully",
			Status:  fiber.StatusOK,
			Data:    product,
		})
	}
}

// Delete Product
func ProductControllerDelete(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, _, ok := getAuthInfo(c)
		if !ok {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Unauthorized",
				Status:  fiber.StatusUnauthorized,
			})
		}

		id, err := helpers.ParseID(c)
		if err != nil {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: "Invalid product ID",
				Status:  fiber.StatusBadRequest,
			})
		}

		var product entity.Product

		// Only the owner can delete their product
		if err := db.WithContext(c.Context()).
			Where("user_id = ?", userID).
			First(&product, id).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return helpers.SendResponse(c, helpers.APIResponse{
					Message: "Product not found",
					Status:  fiber.StatusNotFound,
				})
			}

			return helpers.SendInternalError(c, "Failed to retrieve product", err)
		}

		if err := db.WithContext(c.Context()).Delete(&product).Error; err != nil {
			return helpers.SendInternalError(c, "Failed to delete product", err)
		}

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Product deleted successfully",
			Status:  fiber.StatusOK,
		})
	}
}
