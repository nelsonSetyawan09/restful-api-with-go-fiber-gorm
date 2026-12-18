package helpers

import (
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SortConfig: kolom yang boleh diurutkan (kolom -> arah default) dan kolom default.
type SortConfig struct {
	Columns map[string]string
	Default string
}

// ApplySorting menerapkan ORDER BY dengan whitelist.
// Nilai tidak valid diganti default; tie-breaker id mengikuti arah sorting.
func ApplySorting(query *gorm.DB, sortBy, sortOrder string, sc SortConfig) *gorm.DB {
	sortBy = strings.TrimSpace(sortBy)

	defaultOrder, ok := sc.Columns[sortBy]
	if !ok {
		sortBy = sc.Default
		defaultOrder = sc.Columns[sortBy]
	}

	order := strings.ToLower(strings.TrimSpace(sortOrder))
	if order != "asc" && order != "desc" {
		order = defaultOrder
	}
	desc := order == "desc"

	return query.
		Order(clause.OrderByColumn{Column: clause.Column{Name: sortBy}, Desc: desc}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: desc})
}

// EscapeLike meng-escape karakter wildcard LIKE.
func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
