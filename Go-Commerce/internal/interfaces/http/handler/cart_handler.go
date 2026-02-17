package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/service"
	"go-commerce/internal/interfaces/http/response"
)

type CartHandler struct {
	svc service.CartService
}

func NewCartHandler(svc service.CartService) *CartHandler {
	return &CartHandler{svc: svc}
}

// Get godoc
// @Summary Get cart
// @Description Get authenticated customer cart
// @Tags Cart
// @Produce json
// @Security BearerAuth
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /cart [get]
func (h *CartHandler) Get(c *gin.Context) {
	res, err := h.svc.Get(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}

// AddItem godoc
// @Summary Add cart item
// @Description Add or replace item quantity in cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SwaggerAddCartItemRequest true "Add cart item payload"
// @Success 201 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /cart/items [post]
func (h *CartHandler) AddItem(c *gin.Context) {
	var req dto.AddCartItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if err := h.svc.AddItem(c.Request.Context(), req); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, gin.H{"message": "item added"}, nil)
}

// UpdateItem godoc
// @Summary Update cart item
// @Description Update cart item quantity
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param itemID path string true "Cart item ID"
// @Param request body SwaggerUpdateCartItemRequest true "Update cart item payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /cart/items/{itemID} [patch]
func (h *CartHandler) UpdateItem(c *gin.Context) {
	var req dto.UpdateCartItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if err := h.svc.UpdateItem(c.Request.Context(), c.Param("itemID"), req); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "item updated"}, nil)
}

// DeleteItem godoc
// @Summary Delete cart item
// @Description Delete an item from cart
// @Tags Cart
// @Produce json
// @Security BearerAuth
// @Param itemID path string true "Cart item ID"
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /cart/items/{itemID} [delete]
func (h *CartHandler) DeleteItem(c *gin.Context) {
	if err := h.svc.DeleteItem(c.Request.Context(), c.Param("itemID")); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "item deleted"}, nil)
}

// Clear godoc
// @Summary Clear cart
// @Description Remove all items from authenticated customer cart
// @Tags Cart
// @Produce json
// @Security BearerAuth
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /cart [delete]
func (h *CartHandler) Clear(c *gin.Context) {
	if err := h.svc.Clear(c.Request.Context()); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "cart cleared"}, nil)
}
