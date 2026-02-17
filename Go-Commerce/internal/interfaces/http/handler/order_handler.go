package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/service"
	"go-commerce/internal/interfaces/http/response"
)

type OrderHandler struct {
	svc         service.OrderService
	paymentMode string
	processor   service.PaymentProcessor
}

func NewOrderHandler(svc service.OrderService, paymentMode string, processor service.PaymentProcessor) *OrderHandler {
	return &OrderHandler{svc: svc, paymentMode: paymentMode, processor: processor}
}

// Checkout godoc
// @Summary Checkout cart
// @Description Create order from cart, reserve inventory, and trigger payment flow
// @Tags Order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Idempotency-Key header string false "Idempotency key for safe retries"
// @Param request body SwaggerCheckoutRequest false "Checkout payload"
// @Success 201 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 409 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /orders/checkout [post]
func (h *OrderHandler) Checkout(c *gin.Context) {
	var req dto.CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil && c.Request.ContentLength > 0 {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	req.IdempotencyKey = c.GetHeader("Idempotency-Key")
	res, err := h.svc.Checkout(c.Request.Context(), req, h.paymentMode, h.processor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res, nil)
}

// List godoc
// @Summary List orders
// @Description List orders for authenticated user/seller
// @Tags Order
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param status query string false "Order status filter"
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /orders [get]
func (h *OrderHandler) List(c *gin.Context) {
	query := dto.ListOrdersQuery{
		Page:   mustAtoi(c.Query("page")),
		Size:   mustAtoi(c.Query("size")),
		Status: c.Query("status"),
	}
	res, err := h.svc.List(c.Request.Context(), query)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res.Items, res.Meta)
}

// GetByID godoc
// @Summary Get order
// @Description Get order by ID if permitted by role and ownership
// @Tags Order
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID"
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /orders/{id} [get]
func (h *OrderHandler) GetByID(c *gin.Context) {
	res, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}
