package entity

import "time"

type RefreshToken struct {
	ID                  uint       `json:"id" gorm:"primaryKey"`
	UserID              uint       `json:"user_id" gorm:"not null;index"`
	TokenHash           string     `json:"-" gorm:"type:varchar(64);uniqueIndex;not null"`
	ExpiresAt           time.Time  `json:"expires_at" gorm:"not null"`
	RevokedAt           *time.Time `json:"revoked_at"`
	ReplacedByTokenHash string     `json:"-" gorm:"type:varchar(64)"`
	CreatedAt           time.Time  `json:"created_at"`

	User User `json:"-" gorm:"foreignKey:UserID;references:ID"`
}
