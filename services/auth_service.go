package services

import (
	"context"
	"errors"

	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/repositories"

	"gorm.io/gorm"

	apperrors "go-fiber-gorm/errors"
)

// Custom errors
var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidDateFilter  = errors.New("invalid date filter")
)

type AuthService struct {
	Repo *repositories.UserRepository
}

func NewAuthService(
	repo *repositories.UserRepository,
) *AuthService {

	return &AuthService{
		Repo: repo,
	}
}

// REGISTER
func (s *AuthService) Register(
	ctx context.Context,
	request *req.RegisterReq,
) (*entity.User, error) {

	// Hash password
	hashedPassword, err := helpers.HashPassword(request.Password)
	if err != nil {
		return nil, err
	}

	// Prepare user entity
	user := entity.User{
		Name:     request.Name,
		Email:    request.Email,
		Phone:    request.Phone,
		Address:  request.Address,
		Password: hashedPassword,
		Role:     "user",
	}

	// Save user
	err = s.Repo.Create(ctx, &user)

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, apperrors.ErrDuplicateUser
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// LOGIN
func (s *AuthService) Login(
	ctx context.Context,
	request *req.LoginReq,
) (string, *entity.User, error) {

	// Find user by email
	user, err := s.Repo.FindByEmail(ctx, request.Email)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil, ErrInvalidCredentials
	}

	if err != nil {
		return "", nil, err
	}

	// Check password
	if !helpers.CheckPassword(request.Password, user.Password) {
		return "", nil, ErrInvalidCredentials
	}

	// Generate JWT
	token, err := helpers.GenerateJWT(*user)

	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

// ME
func (s *AuthService) Me(
	ctx context.Context,
	userID uint,
) (*entity.User, error) {

	user, err := s.Repo.FindByID(ctx, userID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
