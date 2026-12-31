package entity

import (
	"go-fiber-gorm/models"
	"time"

	"gorm.io/gorm"
)

const (
	ProductStatusActive   = "active"
	ProductStatusInactive = "inactive"
	ProductStatusDraft    = "draft"
	ProductStatusSuspend  = "suspend"
)

func IsValidProductStatus(status string) bool {
	switch status {
	case ProductStatusActive, ProductStatusInactive, ProductStatusDraft, ProductStatusSuspend:
		return true
	}
	return false
}

// Transisi status yang boleh dilakukan admin: asal -> tujuan
var adminStatusTransitions = map[string]string{
	ProductStatusActive:   ProductStatusSuspend,
	ProductStatusInactive: ProductStatusSuspend,
	ProductStatusSuspend:  ProductStatusDraft,
}

func CanAdminChangeProductStatus(from, to string) bool {
	next, ok := adminStatusTransitions[from]
	return ok && next == to
}

type Product struct {
	ID          uint           `gorm:"primaryKey" json:"-"`
	PublicID    string         `gorm:"type:char(10);uniqueIndex;not null;<-:create" json:"id"`
	Name        string         `gorm:"type:varchar(100);not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Price       int64          `gorm:"type:bigint;not null" json:"price"`
	Stock       int            `gorm:"not null;default:0" json:"stock"`
	Status      string         `gorm:"type:varchar(20);default:active;not null;index" json:"status"`
	ImageURL    []string       `gorm:"serializer:json;type:json" json:"image_url"`
	UserID      uint           `gorm:"not null;index" json:"-"`
	User        *User          `gorm:"foreignKey:UserID" json:"-"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	p.PublicID = models.NewPublicID()
	return nil
}
