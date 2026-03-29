package helpers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// PaginationQuoteList - placeholder struct (RFQ-specific, not needed for auth)
type PaginationQuoteList struct {
	Limit  int
	Page   int
	Total  int64
	Pages  int
	Sort   string
	Order  string
}

// GetLimit returns the limit
func (p *PaginationQuoteList) GetLimit() int {
	return p.Limit
}

// GetOffset returns the offset for database queries
func (p *PaginationQuoteList) GetOffset() int {
	return (p.Page - 1) * p.Limit
}

// GetSort returns the sort field
func (p *PaginationQuoteList) GetSort() string {
	if p.Sort == "" {
		return "created_at"
	}
	return p.Sort
}

// GetOrder returns the sort order
func (p *PaginationQuoteList) GetOrder() string {
	if p.Order == "" {
		return "asc"
	}
	return p.Order
}

func QueryParamPaginationQuoteList(c *fiber.Ctx) (PaginationQuoteList, error) {
	limitParam := c.Query("limit")
	pageParam := c.Query("page")
	sortParam := c.Query("sort")
	orderParam := c.Query("order")

	if limitParam == "" {
		limitParam = "0"
	}

	if pageParam == "" {
		pageParam = "0"
	}

	if sortParam == "" {
		sortParam = "created_at"
	}

	if orderParam == "" {
		orderParam = "asc"
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		return PaginationQuoteList{}, err
	}
	if limit < 0 {
		limit = 1
	}

	page, err := strconv.Atoi(pageParam)
	if err != nil {
		return PaginationQuoteList{}, err
	}
	if page < 0 {
		page = 1
	}

	return PaginationQuoteList{
		Limit: limit,
		Page:  page,
		Sort:  sortParam,
		Order: orderParam,
	}, nil
}
