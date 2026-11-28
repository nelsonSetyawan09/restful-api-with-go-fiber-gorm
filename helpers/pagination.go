package helpers

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

func GetPagination(c fiber.Ctx) (*Pagination, error) {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid page parameter")
	}

	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit < 1 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid limit parameter")
	}

	if limit > 100 {
		limit = 100
	}

	return &Pagination{
		Page:  page,
		Limit: limit,
	}, nil
}

func (p *Pagination) GetOffset() int {
	return (p.Page - 1) * p.Limit
}

func (p *Pagination) SetTotal(total int64) {
	p.Total = total
	p.TotalPages = (total + int64(p.Limit) - 1) / int64(p.Limit)
}
