package migration

import (
	"fmt"
	"go-fiber-gorm/models/entity"

	"gorm.io/gorm"
)

func RunMigration(db *gorm.DB) error {

	err := db.AutoMigrate(
		&entity.User{},
		&entity.Product{},
		&entity.RefreshToken{},
	)
	if err != nil {
		return err
	}

	fmt.Println("database migration")

	return nil
}
