package product

import "go-commerce/internal/domain/common"

type ListFilters struct {
	Pagination common.Pagination
	Query      string
	SortBy     string
	Order      string
	Category   string
	MinPrice   *int64
	MaxPrice   *int64
	SellerID   string
	ActiveOnly bool
}

func (f ListFilters) Normalize() ListFilters {
	f.Pagination = f.Pagination.Normalize()
	if f.SortBy == "" {
		f.SortBy = "created_at"
	}
	if f.Order != "asc" {
		f.Order = "desc"
	}
	return f
}
