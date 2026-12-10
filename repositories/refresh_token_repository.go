package repositories

import (
	"context"
	"errors"
	"time"

	"go-fiber-gorm/models/entity"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrRefreshTokenReuse    = errors.New("refresh token reuse detected")
	ErrRefreshTokenExpired  = errors.New("refresh token expired")
)

type RefreshTokenRepository struct {
	DB *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		DB: db,
	}
}

// Create refresh token
func (r *RefreshTokenRepository) Create(
	ctx context.Context,
	token *entity.RefreshToken,
) error {

	return r.DB.WithContext(ctx).Create(token).Error
}

// Rotate refresh token
func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldTokenHash string,
	newToken *entity.RefreshToken,
) error {

	var resultErr error

	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		var oldToken entity.RefreshToken

		// Lock token row to prevent concurrent rotation
		err := tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).
			Where("token_hash = ?", oldTokenHash).
			First(&oldToken).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRefreshTokenNotFound
		}

		if err != nil {
			return err
		}

		// Token already revoked
		if oldToken.RevokedAt != nil {

			// Revoke all active sessions belonging to this user
			now := time.Now()

			if err := tx.Model(&entity.RefreshToken{}).
				Where("user_id = ? AND revoked_at IS NULL", oldToken.UserID).
				Update("revoked_at", now).Error; err != nil {
				return err
			}

			resultErr = ErrRefreshTokenReuse

			return nil
		}

		// Database expiration check
		if !oldToken.ExpiresAt.After(time.Now()) {

			now := time.Now()

			if err := tx.Model(&oldToken).
				Update("revoked_at", now).Error; err != nil {
				return err
			}

			resultErr = ErrRefreshTokenExpired

			return nil
		}

		// Revoke old token and record replacement
		now := time.Now()

		err = tx.Model(&oldToken).Updates(map[string]interface{}{
			"revoked_at":             now,
			"replaced_by_token_hash": newToken.TokenHash,
		}).Error

		if err != nil {
			return err
		}

		// Save new refresh token
		if err := tx.Create(newToken).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return err
	}

	return resultErr
}

// Revoke token by hash
func (r *RefreshTokenRepository) RevokeByHash(
	ctx context.Context,
	tokenHash string,
) error {

	now := time.Now()

	return r.DB.WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", now).Error
}

// Revoke all tokens by user ID
func (r *RefreshTokenRepository) RevokeAllByUserID(
	ctx context.Context,
	userID uint,
) error {

	now := time.Now()

	return r.DB.WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", now).Error
}
