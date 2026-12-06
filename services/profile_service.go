package services

import (
	"context"
	"errors"
	"strings"

	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/models/resp"
	"go-fiber-gorm/repositories"

	"gorm.io/gorm"

	apperrors "go-fiber-gorm/errors"
)

var (
	ErrDuplicatePhone   = errors.New("Phone number already exists")
	ErrNoFieldsToUpdate = errors.New("No fields to update")

	ErrInvalidCurrentPassword = errors.New("Current password is incorrect")
	ErrSamePassword           = errors.New("New password must be different from current password")
)

type ProfileService struct {
	Repo *repositories.UserRepository
}

func NewProfileService(
	repo *repositories.UserRepository,
) *ProfileService {
	return &ProfileService{
		Repo: repo,
	}
}

// UPDATE PROFILE admin or user
func (s *ProfileService) UpdateProfile(
	ctx context.Context,
	userID uint,
	request *req.UserProfileUpdateReq,
) (*resp.UserResponse, error) {

	// Check user exists
	user, err := s.Repo.FindByID(ctx, userID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	// Normalize input
	updates := map[string]interface{}{}

	if request.Name != nil {
		value := strings.TrimSpace(*request.Name)

		if value != "" {
			request.Name = &value
			updates["name"] = value
		} else {
			request.Name = nil
		}
	}

	if request.Phone != nil {
		value := strings.TrimSpace(*request.Phone)

		if value != "" {
			request.Phone = &value
			updates["phone"] = value
		} else {
			request.Phone = nil
		}
	}

	if request.Address != nil {
		value := strings.TrimSpace(*request.Address)

		if value != "" {
			request.Address = &value
			updates["address"] = value
		} else {
			request.Address = nil
		}
	}

	// Check empty updates
	if len(updates) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	// Validate request
	messages := helpers.ValidateRequest(request)

	if messages != nil {
		return nil, &ValidationError{
			Errors: messages,
		}
	}

	// Update profile
	if err := s.Repo.Update(ctx, user, updates); err != nil {

		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrDuplicatePhone
		}

		return nil, err
	}

	// Retrieve updated user
	return s.Repo.FindResponseByID(ctx, userID)
}
