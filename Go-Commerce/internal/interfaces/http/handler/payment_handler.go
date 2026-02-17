package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/service"
	"go-commerce/internal/interfaces/http/response"
)

type PaymentHandler struct {
	svc service.PaymentService
}

func NewPaymentHandler(svc service.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

// Pay godoc
// @Summary Pay order
// @Description Process mock payment for an order
// @Tags Payment
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderID path string true "Order ID"
// @Param request body SwaggerPayOrderRequest true "Payment payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /payments/{orderID}/pay [post]
func (h *PaymentHandler) Pay(c *gin.Context) {
	var req dto.PayOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.svc.PayOrder(c.Request.Context(), c.Param("orderID"), req.PaymentToken)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}
