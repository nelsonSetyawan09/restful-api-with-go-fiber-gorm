package repositories

import (
	"context"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/resp"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

// Get all users by role
func (r *UserRepository) FindAll(
	ctx context.Context,
	role string,
	search string,
	sortBy string,
	sortOrder string,
	limit int,
	offset int,
) ([]resp.UserResponse, int64, error) {

	query := r.DB.WithContext(ctx).
		Model(&entity.User{}).
		Where("role = ?", role)

	// Search
	if search != "" {
		keyword := "%" + search + "%"

		query = query.Where(
			"name LIKE ? OR email LIKE ? OR phone LIKE ?",
			keyword,
			keyword,
			keyword,
		)
	}

	// Count
	var total int64

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	allowedSort := map[string]bool{
		"name":       true,
		"email":      true,
		"phone":      true,
		"created_at": true,
		"updated_at": true,
	}

	if !allowedSort[sortBy] {
		sortBy = "created_at"
	}

	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	// Retrieve
	var users []resp.UserResponse

	err := query.
		Order(sortBy+" "+sortOrder).
		Select(
			"id",
			"name",
			"email",
			"phone",
			"address",
			"role",
			"created_at",
		).
		Limit(limit).
		Offset(offset).
		Find(&users).Error

	return users, total, err
}

// Find user by ID
func (r *UserRepository) FindByID(
	ctx context.Context,
	userID uint,
) (*entity.User, error) {

	var user entity.User

	err := r.DB.WithContext(ctx).
		First(&user, userID).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Find user response by ID
func (r *UserRepository) FindResponseByID(
	ctx context.Context,
	userID uint,
) (*resp.UserResponse, error) {

	var user resp.UserResponse

	err := r.DB.WithContext(ctx).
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

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Create user
func (r *UserRepository) Create(
	ctx context.Context,
	user *entity.User,
) error {

	return r.DB.WithContext(ctx).Create(user).Error
}

// Update admin or user
func (r *UserRepository) Update(
	ctx context.Context,
	user *entity.User,
	updates map[string]interface{},
) error {

	return r.DB.WithContext(ctx).
		Model(user).
		Updates(updates).Error
}

// Delete user (soft delete)
func (r *UserRepository) Delete(
	ctx context.Context,
	userID uint,
) (int64, error) {

	result := r.DB.WithContext(ctx).
		Delete(&entity.User{}, userID)

	return result.RowsAffected, result.Error
}

// Find User By Email
func (r *UserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*entity.User, error) {

	var user entity.User

	err := r.DB.WithContext(ctx).
		Where("email = ?", email).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}
