package repositories

import (
	"context"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"

	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		DB: db,
	}
}

// Find all products by user
func (r *ProductRepository) FindAll(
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

	query := r.DB.WithContext(ctx).
		Model(&entity.Product{}).
		Where("user_id = ?", userID)

	// Search by name
	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	// Date filter
	var err error

	query, err = helpers.ApplyDateFilter(
		query,
		"created_at",
		createdFrom,
		createdTo,
	)

	if err != nil {
		return nil, 0, err
	}

	// Count total products
	var total int64

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	query = helpers.ApplySorting(
		query,
		sortBy,
		sortOrder,
		[]string{
			"name",
			"price",
			"stock",
			"created_at",
			"updated_at",
		},
	)

	// Retrieve products
	var products []entity.Product

	err = query.
		Offset(offset).
		Limit(limit).
		Find(&products).Error

	return products, total, err
}

// Find product by ID
// ownerID nil means no ownership restriction
func (r *ProductRepository) FindByID(
	ctx context.Context,
	productID uint,
	ownerID *uint,
) (*entity.Product, error) {

	query := r.DB.WithContext(ctx).
		Model(&entity.Product{})

	if ownerID != nil {
		query = query.Where("user_id = ?", *ownerID)
	}

	var product entity.Product

	err := query.First(&product, productID).Error

	if err != nil {
		return nil, err
	}

	return &product, nil
}

// Create product
func (r *ProductRepository) Create(
	ctx context.Context,
	product *entity.Product,
) error {

	return r.DB.WithContext(ctx).
		Create(product).Error
}

// Update product
func (r *ProductRepository) Update(
	ctx context.Context,
	product *entity.Product,
	updates map[string]interface{},
) error {

	return r.DB.WithContext(ctx).
		Model(product).
		Updates(updates).Error
}

// Delete product
func (r *ProductRepository) Delete(
	ctx context.Context,
	product *entity.Product,
) error {

	return r.DB.WithContext(ctx).
		Delete(product).Error
}
