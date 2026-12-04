package services

import (
	"context"
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/models/resp"
	"go-fiber-gorm/repositories"
	"strings"

	"gorm.io/gorm"

	apperrors "go-fiber-gorm/errors"
)

var (
	ErrDuplicatePhone   = errors.New("Phone number already exists")
	ErrNoFieldsToUpdate = errors.New("No fields to update")
	ErrCannotDeleteSelf = errors.New("You cannot delete your own account")
)

type AdminUserService struct {
	Repo *repositories.UserRepository
}

func NewAdminUserService(repo *repositories.UserRepository) *AdminUserService {
	return &AdminUserService{
		Repo: repo,
	}
}

// GET ALL USERS
func (s *AdminUserService) GetAll(
	ctx context.Context,
	search string,
	sortBy string,
	sortOrder string,
	limit int,
	offset int,
) ([]resp.UserResponse, int64, error) {

	search = strings.TrimSpace(search)

	return s.Repo.FindAll(
		ctx,
		search,
		sortBy,
		sortOrder,
		limit,
		offset,
	)
}

// GET USER BY ID
func (s *AdminUserService) GetByID(
	ctx context.Context,
	userID uint,
) (*resp.UserResponse, error) {

	user, err := s.Repo.FindResponseByID(ctx, userID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

// CREATE USER
func (s *AdminUserService) Create(
	ctx context.Context,
	user *req.UserReq,
) (*resp.UserResponse, error) {

	// Normalize
	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	user.Phone = strings.TrimSpace(user.Phone)
	user.Address = strings.TrimSpace(user.Address)
	user.Role = strings.ToLower(strings.TrimSpace(user.Role))

	// Validate
	messages := helpers.ValidateRequest(user)

	if messages != nil {
		return nil, &ValidationError{
			Errors: messages,
		}
	}

	// Hash password
	hashedPassword, err := helpers.HashPassword(user.Password)

	if err != nil {
		return nil, err
	}

	// Create entity
	newUser := entity.User{
		Name:     user.Name,
		Email:    user.Email,
		Phone:    user.Phone,
		Address:  user.Address,
		Password: hashedPassword,
		Role:     user.Role,
	}

	// Save
	if err := s.Repo.Create(ctx, &newUser); err != nil {

		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperrors.ErrDuplicateUser
		}

		return nil, err
	}

	return &resp.UserResponse{
		ID:        newUser.ID,
		Name:      newUser.Name,
		Email:     newUser.Email,
		Phone:     &newUser.Phone,
		Address:   newUser.Address,
		Role:      newUser.Role,
		CreatedAt: newUser.CreatedAt,
	}, nil
}

// UPDATE USER
func (s *AdminUserService) Update(
	ctx context.Context,
	userID uint,
	reqUser *req.UserUpdateReq,
) (*resp.UserResponse, error) {

	// Check user exists
	user, err := s.Repo.FindByID(ctx, userID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	// Normalize
	if reqUser.Name != nil {
		value := strings.TrimSpace(*reqUser.Name)

		if value == "" {
			reqUser.Name = nil
		} else {
			reqUser.Name = &value
		}
	}

	if reqUser.Address != nil {
		value := strings.TrimSpace(*reqUser.Address)

		if value == "" {
			reqUser.Address = nil
		} else {
			reqUser.Address = &value
		}
	}

	if reqUser.Phone != nil {
		value := strings.TrimSpace(*reqUser.Phone)

		if value == "" {
			reqUser.Phone = nil
		} else {
			reqUser.Phone = &value
		}
	}

	// Check empty updates
	if reqUser.Name == nil &&
		reqUser.Address == nil &&
		reqUser.Phone == nil {

		return nil, ErrNoFieldsToUpdate
	}

	// Validation
	messages := helpers.ValidateRequest(reqUser)

	if messages != nil {
		return nil, &ValidationError{
			Errors: messages,
		}
	}

	// Prepare updates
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

	// Update
	if err := s.Repo.Update(ctx, user, updates); err != nil {

		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrDuplicatePhone
		}

		return nil, err
	}

	// Get updated user
	return s.Repo.FindResponseByID(ctx, userID)
}

// DELETE USER
func (s *AdminUserService) Delete(
	ctx context.Context,
	userID uint,
	authUserID uint,
) error {

	// Prevent self deletion
	if userID == authUserID {
		return ErrCannotDeleteSelf
	}

	rowsAffected, err := s.Repo.Delete(ctx, userID)

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return apperrors.ErrUserNotFound
	}

	return nil
}

// Validation error
type ValidationError struct {
	Errors map[string]string
}

func (e *ValidationError) Error() string {
	return "Validation failed"
}
