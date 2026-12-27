package controllers

import (
	"errors"
	apperrors "go-fiber-gorm/errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/models/resp"
	"go-fiber-gorm/services"
	"strings"

	"github.com/gofiber/fiber/v3"
)

type ProductController struct {
	Service *services.ProductService
}

func NewProductController(
	service *services.ProductService,
) *ProductController {
	return &ProductController{
		Service: service,
	}
}

// Reusable error handler
func handleProductError(
	c fiber.Ctx,
	err error,
	message string,
) error {

	var validationErr *services.ValidationError

	switch {
	case errors.As(err, &validationErr):
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Validation failed",
			Status:  fiber.StatusUnprocessableEntity,
			Errors:  validationErr.Errors,
		})

	case errors.Is(err, services.ErrProductNotFound),
		errors.Is(err, services.ErrUserNotFoundForProduct):

		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusNotFound,
		})

	case errors.Is(err, services.ErrNoFieldsToUpdate):
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})

	case errors.Is(err, services.ErrInvalidDateFilter):
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid date format. Use YYYY-MM-DD",
			Status:  fiber.StatusBadRequest,
		})

	default:
		return helpers.SendInternalError(c, message, err)
	}
}

// Reusable pagination and query parameters
func getProductFilters(
	c fiber.Ctx,
) (*helpers.Pagination, string, string, string, string, string, error) {

	pagination, err := helpers.GetPagination(c)

	if err != nil {
		return nil, "", "", "", "", "", err
	}

	search := c.Query("search")
	createdFrom := c.Query("created_from")
	createdTo := c.Query("created_to")
	sortBy := c.Query("sort_by", "created_at")
	sortOrder := c.Query("sort_order", "desc")

	return pagination, search, createdFrom, createdTo, sortBy, sortOrder, nil
}

// GET /api/products
func (ctrl *ProductController) Show(c fiber.Ctx) error {

	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	pagination, search, createdFrom, createdTo, sortBy, sortOrder, err :=
		getProductFilters(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	products, total, err := ctrl.Service.GetAll(
		c.Context(),
		userID,
		search,
		createdFrom,
		createdTo,
		sortBy,
		sortOrder,
		pagination.Limit,
		pagination.GetOffset(),
	)

	if err != nil {
		return handleProductError(c, err, "Failed to retrieve products")
	}

	pagination.SetTotal(total)

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Products retrieved successfully",
		Status:  fiber.StatusOK,
		Data:    resp.NewProductResponses(products),
		Meta:    pagination,
	})
}

// GET /api/products/:id
func (ctrl *ProductController) ShowByID(c fiber.Ctx) error {

	userID, role, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	id, err := helpers.ParsePublicID(c, "id")

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid product ID",
			Status:  fiber.StatusBadRequest,
		})
	}

	var ownerID *uint

	// User can only view their own product.
	// Admin can view all products.
	if role != "admin" {
		ownerID = &userID
	}

	product, err := ctrl.Service.GetByID(
		c.Context(),
		id,
		ownerID,
	)

	if err != nil {
		return handleProductError(c, err, "Failed to retrieve product")
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Product retrieved successfully",
		Status:  fiber.StatusOK,
		Data:    resp.NewProductResponse(product),
	})
}

// POST /api/products
func (ctrl *ProductController) Create(c fiber.Ctx) error {

	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	request := new(req.ProductReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid request body",
			Status:  fiber.StatusBadRequest,
		})
	}

	product, err := ctrl.Service.Create(
		c.Context(),
		userID,
		request,
	)

	if err != nil {
		return handleProductError(c, err, "Failed to create product")
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Product created successfully",
		Status:  fiber.StatusCreated,
		Data:    resp.NewProductResponse(product),
	})
}

// PATCH /api/products/:id
func (ctrl *ProductController) Edit(c fiber.Ctx) error {

	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	id, err := helpers.ParsePublicID(c, "id")

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid product ID",
			Status:  fiber.StatusBadRequest,
		})
	}

	request := new(req.ProductUpdateReq)

	if err := c.Bind().Body(request); err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid request body",
			Status:  fiber.StatusBadRequest,
		})
	}

	product, err := ctrl.Service.Update(
		c.Context(),
		id,
		userID,
		request,
	)

	if err != nil {
		return handleProductError(c, err, "Failed to update product")
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Product updated successfully",
		Status:  fiber.StatusOK,
		Data:    resp.NewProductResponse(product),
	})
}

// DELETE /api/products/:id
func (ctrl *ProductController) Delete(c fiber.Ctx) error {

	userID, _, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	id, err := helpers.ParsePublicID(c, "id")

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid product ID",
			Status:  fiber.StatusBadRequest,
		})
	}

	err = ctrl.Service.Delete(
		c.Context(),
		id,
		userID,
	)

	if err != nil {
		return handleProductError(c, err, "Failed to delete product")
	}

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Product deleted successfully",
		Status:  fiber.StatusOK,
	})
}

// GET /api/admin/users/:userId/products
func (ctrl *ProductController) AdminShowByUser(c fiber.Ctx) error {

	_, role, ok := helpers.GetAuthInfo(c)

	if !ok {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Unauthorized",
			Status:  fiber.StatusUnauthorized,
		})
	}

	if role != "admin" {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Forbidden",
			Status:  fiber.StatusForbidden,
		})
	}

	publicID, err := helpers.ParsePublicID(c, "userId")

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "Invalid user ID",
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

	pagination, search, createdFrom, createdTo, sortBy, sortOrder, err :=
		getProductFilters(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	products, total, err := ctrl.Service.GetByUser(
		c.Context(),
		userID,
		search,
		createdFrom,
		createdTo,
		sortBy,
		sortOrder,
		pagination.Limit,
		pagination.GetOffset(),
	)

	if err != nil {
		return handleProductError(
			c,
			err,
			"Failed to retrieve user products",
		)
	}

	pagination.SetTotal(total)

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Products retrieved successfully",
		Status:  fiber.StatusOK,
		Data:    resp.NewProductResponses(products),
		Meta:    pagination,
	})
}

// GET /api/admin/products
// GET /api/admin/products?user_id=<public_id>
func (ctrl *ProductController) AdminShowAll(c fiber.Ctx) error {

	pagination, search, createdFrom, createdTo, _, sortOrder, err :=
		getProductFilters(c)

	if err != nil {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: err.Error(),
			Status:  fiber.StatusBadRequest,
		})
	}

	// Filter pemilik (opsional)
	var ownerID *uint

	if publicID := strings.TrimSpace(c.Query("user_id")); publicID != "" {
		id, err := ctrl.Service.ResolveUserID(c.Context(), publicID)

		if errors.Is(err, apperrors.ErrUserNotFound) {
			return helpers.SendResponse(c, helpers.APIResponse{
				Message: err.Error(),
				Status:  fiber.StatusNotFound,
			})
		}

		if err != nil {
			return helpers.SendInternalError(c, "Failed to retrieve user", err)
		}

		ownerID = &id
	}

	// Filter status (opsional)
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))

	if status != "" && !entity.IsValidProductStatus(status) {
		return helpers.SendResponse(c, helpers.APIResponse{
			Message: "status must be one of: active inactive draft suspend",
			Status:  fiber.StatusBadRequest,
		})
	}

	products, total, err := ctrl.Service.GetAllForAdmin(
		c.Context(),
		ownerID,
		search,
		createdFrom,
		createdTo,
		sortOrder,
		status,
		pagination.Limit,
		pagination.GetOffset(),
	)

	if err != nil {
		return handleProductError(c, err, "Failed to retrieve products")
	}

	pagination.SetTotal(total)

	return helpers.SendResponse(c, helpers.APIResponse{
		Message: "Products retrieved successfully",
		Status:  fiber.StatusOK,
		Data:    resp.NewProductResponses(products),
		Meta:    pagination,
	})
}
