package services

import (
	"context"
	"errors"
	"go-fiber-gorm/helpers"
	"go-fiber-gorm/models/entity"
	"go-fiber-gorm/models/req"
	"go-fiber-gorm/repositories"
	"time"

	"gorm.io/gorm"

	apperrors "go-fiber-gorm/errors"
)

// Custom errors
var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidDateFilter   = errors.New("invalid date filter")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

type AuthService struct {
	Repo        *repositories.UserRepository
	RefreshRepo *repositories.RefreshTokenRepository
}

func NewAuthService(
	repo *repositories.UserRepository,
	refreshRepo *repositories.RefreshTokenRepository,
) *AuthService {

	return &AuthService{
		Repo:        repo,
		RefreshRepo: refreshRepo,
	}
}

// REGISTER
func (s *AuthService) Register(
	ctx context.Context,
	request *req.RegisterReq,
) (*entity.User, error) {

	hashedPassword, err := helpers.HashPassword(request.Password)

	if err != nil {
		return nil, err
	}

	user := entity.User{
		Name:     request.Name,
		Email:    request.Email,
		Phone:    request.Phone,
		Address:  request.Address,
		Password: hashedPassword,
		Status:   entity.StatusPending,
		Role:     "user",
	}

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
) (string, string, *entity.User, error) {

	user, err := s.Repo.FindByEmail(ctx, request.Email)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", nil, ErrInvalidCredentials
	}

	if err != nil {
		return "", "", nil, err
	}

	if !helpers.CheckPassword(request.Password, user.Password) {
		return "", "", nil, ErrInvalidCredentials
	}

	// Generate access token
	accessToken, err := helpers.GenerateAccessToken(*user)

	if err != nil {
		return "", "", nil, err
	}

	// Generate refresh token
	refreshToken, err := helpers.GenerateRefreshToken(*user)

	if err != nil {
		return "", "", nil, err
	}

	// Store refresh token hash
	refreshTokenEntity := entity.RefreshToken{
		UserID:    user.ID,
		TokenHash: helpers.HashRefreshToken(refreshToken),
		ExpiresAt: getRefreshTokenExpiry(refreshToken),
	}

	err = s.RefreshRepo.Create(ctx, &refreshTokenEntity)

	if err != nil {
		return "", "", nil, err
	}

	return accessToken, refreshToken, user, nil
}

// REFRESH TOKEN
func (s *AuthService) RefreshToken(
	ctx context.Context,
	tokenString string,
) (string, string, error) {
	// Parse and validate JWT
	claims, err := helpers.ParseJWT(tokenString)

	if err != nil || claims.TokenType != "refresh" || claims.UserID == 0 {
		return "", "", ErrInvalidRefreshToken
	}

	// Find user
	user, err := s.Repo.FindByID(ctx, claims.UserID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", ErrInvalidRefreshToken
	}

	if err != nil {
		return "", "", err
	}

	// Generate new access token
	accessToken, err := helpers.GenerateAccessToken(*user)

	if err != nil {
		return "", "", err
	}

	// Generate new refresh token
	refreshToken, err := helpers.GenerateRefreshToken(*user)

	if err != nil {
		return "", "", err
	}

	oldTokenHash := helpers.HashRefreshToken(tokenString)

	newToken := entity.RefreshToken{
		UserID:    user.ID,
		TokenHash: helpers.HashRefreshToken(refreshToken),
		ExpiresAt: getRefreshTokenExpiry(refreshToken),
	}

	// Atomic token rotation
	err = s.RefreshRepo.Rotate(
		ctx,
		oldTokenHash,
		&newToken,
	)

	if errors.Is(err, repositories.ErrRefreshTokenReuse) {
		return "", "", ErrInvalidRefreshToken
	}

	if errors.Is(err, repositories.ErrRefreshTokenExpired) ||
		errors.Is(err, repositories.ErrRefreshTokenNotFound) {
		return "", "", ErrInvalidRefreshToken
	}

	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// LOGOUT
func (s *AuthService) Logout(
	ctx context.Context,
	userID uint,
) error {

	return s.RefreshRepo.RevokeAllByUserID(ctx, userID)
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

// Get refresh token expiry from JWT
func getRefreshTokenExpiry(tokenString string) time.Time {

	claims, err := helpers.ParseJWT(tokenString)

	if err != nil {
		return time.Now()
	}

	if claims.ExpiresAt == nil {
		return time.Now()
	}

	return claims.ExpiresAt.Time
}
