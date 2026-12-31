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
		query = query.Where("name LIKE ?", "%"+helpers.EscapeLike(search)+"%")
	}

	// Date filter
	query, err := helpers.ApplyDateFilter(query, "created_at", createdFrom, createdTo)
	if err != nil {
		return nil, 0, err
	}

	// Count
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	query = helpers.ApplySorting(query, sortBy, sortOrder, ProductSort)

	// Retrieve
	products := make([]entity.Product, 0)

	err = query.
		Preload("User", selectOwner).
		Offset(offset).
		Limit(limit).
		Find(&products).Error

	return products, total, err
}

// Find product by public ID
// ownerID nil means no ownership restriction
func (r *ProductRepository) FindByPublicID(
	ctx context.Context,
	publicID string,
	ownerID *uint,
) (*entity.Product, error) {

	query := r.DB.WithContext(ctx).
		Model(&entity.Product{})

	if ownerID != nil {
		query = query.Where("user_id = ?", *ownerID)
	}

	var product entity.Product

	err := query.
		Preload("User", selectOwner).
		Where("public_id = ?", publicID).
		First(&product).Error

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

// selectOwner hanya mengambil kolom pemilik yang dibutuhkan response.
func selectOwner(db *gorm.DB) *gorm.DB {
	return db.Select("id", "public_id", "name", "email")
}

// FindAllForAdmin mengambil product dari semua user,
// diurutkan berdasarkan created_at lalu id.
func (r *ProductRepository) FindAllForAdmin(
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

	query := r.DB.WithContext(ctx).Model(&entity.Product{})

	if ownerID != nil {
		query = query.Where("user_id = ?", *ownerID)
	}

	if search != "" {
		query = query.Where("name LIKE ?", "%"+helpers.EscapeLike(search)+"%")
	}

	// Status
	if status != "" {
		query = query.Where("status = ?", status)

	}

	query, err := helpers.ApplyDateFilter(query, "created_at", createdFrom, createdTo)
	if err != nil {
		return nil, 0, err
	}

	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// ORDER BY created_at, id (default desc)
	query = helpers.ApplySorting(query, sortBy, sortOrder, ProductSort)

	products := make([]entity.Product, 0)

	err = query.
		Preload("User", selectOwner).
		Offset(offset).
		Limit(limit).
		Find(&products).Error

	return products, total, err
}
