package repositories

import "go-fiber-gorm/helpers"

var UserSort = helpers.SortConfig{
	Columns: map[string]string{
		"name":       "asc",
		"email":      "asc",
		"phone":      "asc",
		"created_at": "desc",
		"updated_at": "desc",
	},
	Default: "created_at",
}

var ProductSort = helpers.SortConfig{
	Columns: map[string]string{
		"name":       "asc",
		"price":      "asc",
		"stock":      "desc",
		"created_at": "desc",
		"updated_at": "desc",
	},
	Default: "created_at",
}
