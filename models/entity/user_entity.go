package entity

import (
	"go-fiber-gorm/models"
	"time"

	"gorm.io/gorm"
)

const (
	StatusActive   = "active"
	StatusInactive = "inactive"
	StatusPending  = "pending"
)

func IsValidUserStatus(status string) bool {
	switch status {
	case StatusActive, StatusInactive, StatusPending:
		return true
	}
	return false
}

type User struct {
	ID        uint           `json:"-" gorm:"primaryKey"`
	PublicID  string         `gorm:"type:char(10);uniqueIndex;not null;<-:create" json:"id"`
	Name      string         `json:"name" gorm:"type:varchar(255);not null"`
	Email     string         `json:"email" gorm:"type:varchar(255);uniqueIndex;not null"`
	Phone     string         `json:"phone" gorm:"type:varchar(20);uniqueIndex;not null"`
	Address   string         `json:"address" gorm:"type:text;not null"`
	Password  string         `json:"-" gorm:"type:varchar(255);not null"`
	Role      string         `json:"role" gorm:"type:varchar(50);default:user;not null"`
	Status    string         `json:"status" gorm:"type:varchar(20);default:active;not null;index"`
	Products  []Product      `gorm:"foreignKey:UserID" json:"products,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.PublicID = models.NewPublicID()
	return nil
}
