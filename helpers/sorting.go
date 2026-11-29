package helpers

import (
	"strings"

	"gorm.io/gorm"
)

func ApplyUserSorting(query *gorm.DB, sortBy string, sortOrder string) *gorm.DB {

	// Kolom yang diperbolehkan untuk sorting
	allowedSort := map[string]bool{
		"name":       true,
		"email":      true,
		"created_at": true,
		"updated_at": true,
	}

	sortBy = strings.ToLower(strings.TrimSpace(sortBy))
	sortOrder = strings.ToLower(strings.TrimSpace(sortOrder))

	// Default sorting
	if !allowedSort[sortBy] {
		sortBy = "created_at"
	}

	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "asc"
	}

	return query.Order(sortBy + " " + sortOrder)
}
