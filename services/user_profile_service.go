package services

import (
	"context"
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/repositories"

	"gorm.io/gorm"

	apperrors "go-fiber-gorm/errors"
)

// User Profile Service
type UserProfileService struct {
	Repo *repositories.UserRepository
}

func NewUserProfileService(
	repo *repositories.UserRepository,
) *UserProfileService {
	return &UserProfileService{
		Repo: repo,
	}
}

// CHANGE PASSWORD
func (s *UserProfileService) ChangePassword(
	ctx context.Context,
	userID uint,
	request *req.UserChangePasswordReq,
) error {

	// Check user exists
	user, err := s.Repo.FindByID(ctx, userID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.ErrUserNotFound
	}

	if err != nil {
		return err
	}

	// Verify current password
	if !helpers.CheckPassword(request.CurrentPassword, user.Password) {
		return ErrInvalidCurrentPassword
	}

	// Check new password is different
	if request.CurrentPassword == request.NewPassword {
		return ErrSamePassword
	}

	// Hash new password
	hashedPassword, err := helpers.HashPassword(request.NewPassword)

	if err != nil {
		return err
	}

	// Update password
	return s.Repo.Update(ctx, user, map[string]interface{}{
		"password": hashedPassword,
	})
}
