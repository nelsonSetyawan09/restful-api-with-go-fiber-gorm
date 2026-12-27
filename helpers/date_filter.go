package helpers

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

var ErrInvalidDateFilter = errors.New("invalid date filter")

func ApplyDateFilter(query *gorm.DB, column string, dateFrom string, dateTo string) (*gorm.DB, error) {

	if dateFrom != "" {
		from, err := time.Parse("2006-01-02", dateFrom)
		if err != nil {
			return nil, ErrInvalidDateFilter
		}

		query = query.Where(column+" >= ?", from)
	}

	if dateTo != "" {
		to, err := time.Parse("2006-01-02", dateTo)
		if err != nil {
			return nil, ErrInvalidDateFilter
		}

		// Include the entire end date
		to = to.AddDate(0, 0, 1)

		query = query.Where(column+" < ?", to)
	}

	return query, nil
}
