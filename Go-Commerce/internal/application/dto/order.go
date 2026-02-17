package dto

import "go-commerce/internal/domain/common"

type CheckoutRequest struct {
	PaymentToken   string `json:"payment_token"`
	IdempotencyKey string `json:"-"`
}

type OrderItemResponse struct {
	ID          string `json:"id"`
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int64  `json:"quantity"`
	UnitPrice   int64  `json:"unit_price_cents"`
	Subtotal    int64  `json:"subtotal_cents"`
}

type OrderResponse struct {
	ID         string              `json:"id"`
	UserID     string              `json:"user_id"`
	SellerID   string              `json:"seller_id"`
	Status     string              `json:"status"`
	TotalCents int64               `json:"total_cents"`
	Items      []OrderItemResponse `json:"items"`
}

type ListOrdersQuery struct {
	Page   int
	Size   int
	Status string
}

type ListOrdersResponse struct {
	Items []OrderResponse `json:"items"`
	Meta  common.PageMeta `json:"meta"`
}
