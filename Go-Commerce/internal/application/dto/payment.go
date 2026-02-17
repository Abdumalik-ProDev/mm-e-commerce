package dto

type PayOrderRequest struct {
	PaymentToken string `json:"payment_token" validate:"required"`
}

type PaymentResponse struct {
	OrderID       string `json:"order_id"`
	Status        string `json:"status"`
	ProviderRef   string `json:"provider_ref"`
	FailureReason string `json:"failure_reason,omitempty"`
}
