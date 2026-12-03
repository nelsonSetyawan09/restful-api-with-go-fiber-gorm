package helpers

import (
	"strings"

	"gorm.io/gorm"
)

func ApplySorting(query *gorm.DB, sortBy string, sortOrder string, allowedSort []string) *gorm.DB {

	sortBy = strings.ToLower(strings.TrimSpace(sortBy))
	sortOrder = strings.ToLower(strings.TrimSpace(sortOrder))

	// Default sorting
	allowed := false

	for _, column := range allowedSort {
		if sortBy == column {
			allowed = true
			break
		}
	}

	if !allowed {
		sortBy = "created_at"
	}

	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	return query.Order(sortBy + " " + sortOrder)
}
