package handler

type SwaggerErrorBody struct {
	Code    string `json:"code" example:"VALIDATION_ERROR"`
	Message string `json:"message" example:"invalid payload"`
}

type SwaggerEnvelope struct {
	Data  map[string]interface{} `json:"data,omitempty"`
	Meta  map[string]interface{} `json:"meta,omitempty"`
	Error *SwaggerErrorBody      `json:"error,omitempty"`
}

// SwaggerRegisterRequest is a swagger-only schema for registration.
type SwaggerRegisterRequest struct {
	Email    string `json:"email" example:"customer@example.com"`
	Password string `json:"password" example:"StrongPass123"`
	FullName string `json:"full_name" example:"Jane Doe"`
	Role     string `json:"role" example:"customer"`
}

type SwaggerLoginRequest struct {
	Email    string `json:"email" example:"customer@example.com"`
	Password string `json:"password" example:"StrongPass123"`
}

type SwaggerRefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type SwaggerUpdateProfileRequest struct {
	FullName string `json:"full_name" example:"Jane Updated"`
}

type SwaggerCreateSellerRequest struct {
	Email    string `json:"email" example:"seller@example.com"`
	Password string `json:"password" example:"StrongPass123"`
	FullName string `json:"full_name" example:"Seller Name"`
}

type SwaggerCreateProductRequest struct {
	Name        string `json:"name" example:"Wireless Mouse"`
	Description string `json:"description" example:"Ergonomic wireless mouse"`
	Category    string `json:"category" example:"electronics"`
	PriceCents  int64  `json:"price_cents" example:"2999"`
	Active      bool   `json:"active" example:"true"`
}

type SwaggerUpdateProductRequest struct {
	Name        string `json:"name,omitempty" example:"Wireless Mouse v2"`
	Description string `json:"description,omitempty" example:"Updated description"`
	Category    string `json:"category,omitempty" example:"electronics"`
	PriceCents  int64  `json:"price_cents,omitempty" example:"3499"`
	Active      bool   `json:"active,omitempty" example:"true"`
}

type SwaggerAddCartItemRequest struct {
	ProductID string `json:"product_id" example:"11111111-1111-1111-1111-111111111111"`
	Quantity  int64  `json:"quantity" example:"2"`
}

type SwaggerUpdateCartItemRequest struct {
	Quantity int64 `json:"quantity" example:"3"`
}

type SwaggerCheckoutRequest struct {
	PaymentToken string `json:"payment_token" example:"tok_test"`
}

type SwaggerPayOrderRequest struct {
	PaymentToken string `json:"payment_token" example:"tok_test"`
}

type SwaggerUpdateInventoryRequest struct {
	Stock int64 `json:"stock" example:"50"`
}
