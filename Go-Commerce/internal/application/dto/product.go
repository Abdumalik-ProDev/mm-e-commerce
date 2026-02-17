package dto

import "go-commerce/internal/domain/common"

type CreateProductRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=120"`
	Description string `json:"description" validate:"max=2000"`
	Category    string `json:"category" validate:"required,max=120"`
	PriceCents  int64  `json:"price_cents" validate:"required,gt=0"`
	Active      bool   `json:"active"`
}

type UpdateProductRequest struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=120"`
	Description string `json:"description" validate:"omitempty,max=2000"`
	Category    string `json:"category" validate:"omitempty,max=120"`
	PriceCents  *int64 `json:"price_cents" validate:"omitempty,gt=0"`
	Active      *bool  `json:"active"`
}

type ListProductsQuery struct {
	Page     int
	Size     int
	Q        string
	Sort     string
	Order    string
	Category string
	MinPrice *int64
	MaxPrice *int64
	SellerID string
}

type ProductResponse struct {
	ID          string `json:"id"`
	SellerID    string `json:"seller_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceCents  int64  `json:"price_cents"`
	Active      bool   `json:"active"`
}

type ListProductsResponse struct {
	Items []ProductResponse `json:"items"`
	Meta  common.PageMeta   `json:"meta"`
}
