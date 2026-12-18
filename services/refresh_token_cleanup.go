package services

import (
	"time"

	"go-fiber-gorm/models/entity"

	"gorm.io/gorm"
)

func CleanupExpiredRefreshTokens(db *gorm.DB) error {
	result := db.
		Where("expires_at < ? OR revoked_at IS NOT NULL", time.Now()).
		Delete(&entity.RefreshToken{})

	return result.Error
}

func StartRefreshTokenCleanup(db *gorm.DB) {
	ticker := time.NewTicker(24 * time.Hour)

	go func() {
		defer ticker.Stop()

		// Jalankan sekali ketika aplikasi dimulai.
		if err := CleanupExpiredRefreshTokens(db); err != nil {
		}

		for range ticker.C {
			if err := CleanupExpiredRefreshTokens(db); err != nil {
				continue
			}

		}
	}()
}
