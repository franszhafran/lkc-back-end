package helpers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// PaginationFillList - placeholder struct (RFQ-specific, not needed for auth)
type PaginationFillList struct {
	Limit  int
	Page   int
	Total  int64
	Pages  int
	Sort   string
	Order  string
}

// GetOffset returns the offset for database queries
func (p *PaginationFillList) GetOffset() int {
	return (p.Page - 1) * p.Limit
}

// GetLimit returns the limit
func (p *PaginationFillList) GetLimit() int {
	return p.Limit
}

// GetSort returns the sort field
func (p *PaginationFillList) GetSort() string {
	if p.Sort == "" {
		return "id"
	}
	return p.Sort
}

// GetOrder returns the sort order
func (p *PaginationFillList) GetOrder() string {
	if p.Order == "" {
		return "asc"
	}
	return p.Order
}

func QueryParamPaginationFillList(c *fiber.Ctx) (PaginationFillList, error) {
	limitParam := c.Query("limit")
	pageParam := c.Query("page")
	orderParam := c.Query("order")

	if limitParam == "" {
		limitParam = "0"
	}

	if pageParam == "" {
		pageParam = "0"
	}

	if orderParam == "" {
		orderParam = "asc"
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		return PaginationFillList{}, err
	}
	if limit < 0 {
		limit = 1
	}

	page, err := strconv.Atoi(pageParam)
	if err != nil {
		return PaginationFillList{}, err
	}
	if page < 0 {
		page = 1
	}

	return PaginationFillList{
		Limit: limit,
		Page:  page,
		Order: orderParam,
	}, nil
}
