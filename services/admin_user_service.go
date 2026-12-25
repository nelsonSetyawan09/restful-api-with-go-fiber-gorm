package services

import (
	"context"
	"errors"
	"go-fiber-gorm/models/resp"
	"go-fiber-gorm/repositories"
	"strings"

	"gorm.io/gorm"

	apperrors "go-fiber-gorm/errors"
)

var (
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

// GET ALL USERS BY ROLE
func (s *AdminUserService) GetAll(
	ctx context.Context,
	role string,
	search string,
	sortBy string,
	sortOrder string,
	status string,
	limit int,
	offset int,
) ([]resp.UserResponse, int64, error) {

	search = strings.TrimSpace(search)

	return s.Repo.FindAll(
		ctx,
		role,
		search,
		sortBy,
		sortOrder,
		status,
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

// ResolveUserID mengubah public ID menjadi ID internal.
func (s *AdminUserService) ResolveUserID(ctx context.Context, publicID string) (uint, error) {
	user, err := s.Repo.FindByPublicID(ctx, publicID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, apperrors.ErrUserNotFound
	}

	if err != nil {
		return 0, err
	}

	return user.ID, nil
}
