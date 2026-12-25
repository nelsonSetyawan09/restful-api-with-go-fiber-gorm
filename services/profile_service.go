package services

import (
	"context"
	"errors"
	"strings"

	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/models/resp"
	"go-fiber-gorm/repositories"

	"gorm.io/gorm"

	apperrors "go-fiber-gorm/errors"
)

var (
	ErrDuplicatePhone   = errors.New("Phone number already exists")
	ErrNoFieldsToUpdate = errors.New("No fields to update")

	ErrCannotDeactivateSelf = errors.New("You cannot deactivate your own account")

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

// UPDATE PROFILE (self) - admin or user
// is_active is ignored here, only admin can change it via AdminUpdateUser
func (s *ProfileService) UpdateProfile(
	ctx context.Context,
	userID uint,
	request *req.UserProfileUpdateReq,
) (*resp.UserResponse, error) {
	return s.update(ctx, userID, &req.AdminUpdateUserRequest{
		UserProfileUpdateReq: *request,
	})
}

// UPDATE USER BY ADMIN (same rules as profile update + is_active)
func (s *ProfileService) AdminUpdateUser(
	ctx context.Context,
	targetUserID uint,
	authUserID uint,
	request *req.AdminUpdateUserRequest,
) (*resp.UserResponse, error) {

	if targetUserID == authUserID && request.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*request.Status))

		if status != "" && status != entity.StatusActive {
			return nil, ErrCannotDeactivateSelf
		}
	}

	return s.update(ctx, targetUserID, request)
}

// Shared update logic
func (s *ProfileService) update(
	ctx context.Context,
	userID uint,
	request *req.AdminUpdateUserRequest,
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

	if request.Status != nil {
		value := strings.ToLower(strings.TrimSpace(*request.Status))

		if value != "" {
			request.Status = &value
			updates["status"] = value
		} else {
			request.Status = nil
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

// ResolveUserID mengubah public ID menjadi ID internal.
func (s *ProfileService) ResolveUserID(ctx context.Context, publicID string) (uint, error) {
	user, err := s.Repo.FindByPublicID(ctx, publicID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, apperrors.ErrUserNotFound
	}

	if err != nil {
		return 0, err
	}

	return user.ID, nil
}
