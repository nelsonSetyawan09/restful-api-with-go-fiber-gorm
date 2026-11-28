package helpers

import (
	"go-fiber-gorm/models/entity"

	"gorm.io/gorm"
)

func FindUserByID(db *gorm.DB, id uint) (*entity.User, error) {
	var user entity.User

	err := db.First(&user, id).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}
