package helpers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Pagination struct for pagination support
type Pagination struct {
	Limit  int
	Page   int
	Total  int64
	Pages  int
	Sort   string
	Order  string
}

// GetOffset returns the offset for database queries
func (p *Pagination) GetOffset() int {
	return (p.Page - 1) * p.Limit
}

// GetLimit returns the limit
func (p *Pagination) GetLimit() int {
	return p.Limit
}

// GetSort returns the sort field
func (p *Pagination) GetSort() string {
	if p.Sort == "" {
		return "id"
	}
	return p.Sort
}

// GetOrder returns the sort order
func (p *Pagination) GetOrder() string {
	if p.Order == "" {
		return "asc"
	}
	return p.Order
}

func QueryParamPagination(c *fiber.Ctx) (Pagination, error) {
	limitParam := c.Query("limit")
	pageParam := c.Query("page")

	if limitParam == "" {
		limitParam = "0"
	}

	if pageParam == "" {
		pageParam = "0"
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		return Pagination{}, err
	}
	if limit < 0 {
		limit = 1
	}

	page, err := strconv.Atoi(pageParam)
	if err != nil {
		return Pagination{}, err
	}
	if page < 0 {
		page = 1
	}

	return Pagination{
		Limit: limit,
		Page:  page,
	}, nil
}
