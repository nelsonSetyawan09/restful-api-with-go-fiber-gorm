package services

import (
	"context"
	"errors"
	"fmt"
	apperrors "go-fiber-gorm/errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/repositories"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrProductNotFound         = errors.New("Product not found")
	ErrUserNotFoundForProduct  = errors.New("User not found")
	ErrInvalidStatusTransition = errors.New("Invalid status transition")
)

type ProductService struct {
	ProductRepo *repositories.ProductRepository
	UserRepo    *repositories.UserRepository
}

func NewProductService(
	productRepo *repositories.ProductRepository,
	userRepo *repositories.UserRepository,
) *ProductService {

	return &ProductService{
		ProductRepo: productRepo,
		UserRepo:    userRepo,
	}
}

// GET PRODUCTS
func (s *ProductService) GetAll(
	ctx context.Context,
	userID uint,
	search string,
	createdFrom string,
	createdTo string,
	sortBy string,
	sortOrder string,
	limit int,
	offset int,
) ([]entity.Product, int64, error) {

	return s.ProductRepo.FindAll(
		ctx,
		userID,
		strings.TrimSpace(search),
		createdFrom,
		createdTo,
		sortBy,
		sortOrder,
		limit,
		offset,
	)
}

// GET PRODUCT BY ID
func (s *ProductService) GetByID(
	ctx context.Context,
	publicID string,
	userID *uint,
) (*entity.Product, error) {

	product, err := s.ProductRepo.FindByPublicID(
		ctx,
		publicID,
		userID,
	)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}

	if err != nil {
		return nil, err
	}

	return product, nil
}

// CREATE PRODUCT
func (s *ProductService) Create(
	ctx context.Context,
	userID uint,
	request *req.ProductReq,
) (*entity.Product, error) {

	// Normalize input
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)

	for i, url := range request.ImageURL {
		request.ImageURL[i] = strings.TrimSpace(url)
	}

	// Validate request
	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return nil, &ValidationError{
			Errors: messages,
		}
	}

	request.Status = strings.ToLower(strings.TrimSpace(request.Status))

	// Additional pointer validation
	if request.Stock == nil {
		return nil, &ValidationError{
			Errors: map[string]string{
				"stock": "Stock is required",
			},
		}
	}

	// Create entity
	product := entity.Product{
		UserID:      userID,
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		Stock:       *request.Stock,
		ImageURL:    request.ImageURL,
		Status:      request.Status,
	}

	// Save to database
	if err := s.ProductRepo.Create(ctx, &product); err != nil {
		return nil, err
	}

	// Muat ulang agar data pemilik (User) ikut terisi
	return s.ProductRepo.FindByPublicID(ctx, product.PublicID, &userID)
}

// UPDATE PRODUCT
func (s *ProductService) Update(
	ctx context.Context,
	publicID string,
	userID uint,
	request *req.ProductUpdateReq,
) (*entity.Product, error) {

	// Check product ownership
	product, err := s.ProductRepo.FindByPublicID(
		ctx,
		publicID,
		&userID,
	)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}

	if err != nil {
		return nil, err
	}

	// Normalize name
	if request.Name != nil {
		value := strings.TrimSpace(*request.Name)

		if value == "" {
			request.Name = nil
		} else {
			request.Name = &value
		}
	}

	// Normalize description
	if request.Description != nil {
		value := strings.TrimSpace(*request.Description)

		if value == "" {
			request.Description = nil
		} else {
			request.Description = &value
		}
	}

	// Normalize status
	if request.Status != nil {
		value := strings.ToLower(strings.TrimSpace(*request.Status))

		if value == "" {
			request.Status = nil
		} else {
			request.Status = &value
		}
	}

	// Normalize image URLs
	if request.ImageURL != nil {
		for i, url := range *request.ImageURL {
			(*request.ImageURL)[i] = strings.TrimSpace(url)
		}
	}

	// Validate request
	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return nil, &ValidationError{
			Errors: messages,
		}
	}

	// Prepare updates
	updates := map[string]interface{}{}

	if request.Name != nil {
		updates["name"] = *request.Name
	}

	if request.Description != nil {
		updates["description"] = *request.Description
	}

	if request.Price != nil {
		updates["price"] = *request.Price
	}

	if request.Stock != nil {
		updates["stock"] = *request.Stock
	}

	if request.ImageURL != nil {
		updates["image_url"] = *request.ImageURL
	}

	if request.Status != nil {
		updates["status"] = *request.Status
	}

	// Check empty updates
	if len(updates) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	// Update product
	if err := s.ProductRepo.Update(
		ctx,
		product,
		updates,
	); err != nil {
		return nil, err
	}

	// Retrieve updated product
	return s.ProductRepo.FindByPublicID(
		ctx,
		publicID,
		&userID,
	)
}

// DELETE PRODUCT
func (s *ProductService) Delete(
	ctx context.Context,
	publicID string,
	userID uint,
) error {

	// Check product ownership
	product, err := s.ProductRepo.FindByPublicID(
		ctx,
		publicID,
		&userID,
	)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrProductNotFound
	}

	if err != nil {
		return err
	}

	// Delete product
	return s.ProductRepo.Delete(ctx, product)
}

// ResolveUserID mengubah public ID menjadi ID internal.
func (s *ProductService) ResolveUserID(ctx context.Context, publicID string) (uint, error) {
	user, err := s.UserRepo.FindByPublicID(ctx, publicID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, apperrors.ErrUserNotFound
	}

	if err != nil {
		return 0, err
	}

	return user.ID, nil
}

// ADMIN: GET ALL PRODUCTS (opsional per user)
func (s *ProductService) GetAllForAdmin(
	ctx context.Context,
	ownerID *uint,
	search string,
	createdFrom string,
	createdTo string,
	sortBy string,
	sortOrder string,
	status string,
	limit int,
	offset int,
) ([]entity.Product, int64, error) {

	return s.ProductRepo.FindAllForAdmin(
		ctx,
		ownerID,
		strings.TrimSpace(search),
		createdFrom,
		createdTo,
		sortBy,
		sortOrder,
		status,
		limit,
		offset,
	)
}

// ADMIN: UPDATE STATUS PRODUCT
func (s *ProductService) UpdateStatus(
	ctx context.Context,
	publicID string,
	request *req.ProductStatusUpdateReq,
) (*entity.Product, error) {
	request.Status = strings.ToLower(strings.TrimSpace(request.Status))

	if messages := helpers.ValidateRequest(request); messages != nil {
		return nil, &ValidationError{Errors: messages}
	}

	// nil = tanpa filter pemilik
	product, err := s.ProductRepo.FindByPublicID(ctx, publicID, nil)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	if !entity.CanAdminChangeProductStatus(product.Status, request.Status) {
		return nil, fmt.Errorf("%w: cannot change from %s to %s",
			ErrInvalidStatusTransition, product.Status, request.Status)
	}

	if err := s.ProductRepo.Update(ctx, product, map[string]interface{}{
		"status": request.Status,
	}); err != nil {
		return nil, err
	}

	return s.ProductRepo.FindByPublicID(ctx, publicID, nil)
}
