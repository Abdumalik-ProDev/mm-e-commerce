package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/service"
	idto "go-commerce/internal/interfaces/http/dto"
	"go-commerce/internal/interfaces/http/response"
)

type InventoryHandler struct {
	svc service.InventoryService
}

func NewInventoryHandler(svc service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

// Get godoc
// @Summary Get inventory
// @Description Get inventory by product ID
// @Tags Inventory
// @Produce json
// @Param productID path string true "Product ID"
// @Success 200 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /inventory/{productID} [get]
func (h *InventoryHandler) Get(c *gin.Context) {
	res, err := h.svc.Get(c.Request.Context(), c.Param("productID"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}

// Update godoc
// @Summary Update inventory stock
// @Description Upsert stock for a product (seller owns product or admin)
// @Tags Inventory
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param productID path string true "Product ID"
// @Param request body SwaggerUpdateInventoryRequest true "Update inventory payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /inventory/{productID} [put]
func (h *InventoryHandler) Update(c *gin.Context) {
	var req idto.UpdateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if err := h.svc.UpdateStock(c.Request.Context(), c.Param("productID"), req.Stock); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "inventory updated"}, nil)
}
