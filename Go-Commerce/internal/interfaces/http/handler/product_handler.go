package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/service"
	"go-commerce/internal/interfaces/http/response"
)

type ProductHandler struct {
	svc service.ProductService
}

func NewProductHandler(svc service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// Create godoc
// @Summary Create product
// @Description Create a product (seller or admin)
// @Tags Product
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SwaggerCreateProductRequest true "Create product payload"
// @Success 201 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res, nil)
}

// Update godoc
// @Summary Update product
// @Description Update product fields (seller owns product, admin can update any)
// @Tags Product
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID"
// @Param request body SwaggerUpdateProductRequest true "Update product payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /products/{id} [patch]
func (h *ProductHandler) Update(c *gin.Context) {
	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}

// Delete godoc
// @Summary Delete product
// @Description Delete a product (seller owns product, admin can delete any)
// @Tags Product
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID"
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "deleted"}, nil)
}

// GetByID godoc
// @Summary Get product
// @Description Get a product by ID
// @Tags Product
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /products/{id} [get]
func (h *ProductHandler) GetByID(c *gin.Context) {
	res, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}

// List godoc
// @Summary List products
// @Description List products with pagination, search, sorting, and filters
// @Tags Product
// @Produce json
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param q query string false "Search query"
// @Param sort query string false "Sort field (created_at|price|name)"
// @Param order query string false "Sort order (asc|desc)"
// @Param category query string false "Category filter"
// @Param seller_id query string false "Seller ID filter"
// @Param min_price query int false "Minimum price (cents)"
// @Param max_price query int false "Maximum price (cents)"
// @Success 200 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /products [get]
func (h *ProductHandler) List(c *gin.Context) {
	query := dto.ListProductsQuery{
		Page:     mustAtoi(c.Query("page")),
		Size:     mustAtoi(c.Query("size")),
		Q:        c.Query("q"),
		Sort:     c.Query("sort"),
		Order:    c.Query("order"),
		Category: c.Query("category"),
		SellerID: c.Query("seller_id"),
	}
	if s := c.Query("min_price"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			query.MinPrice = &n
		}
	}
	if s := c.Query("max_price"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			query.MaxPrice = &n
		}
	}
	res, err := h.svc.List(c.Request.Context(), query)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res.Items, res.Meta)
}

func mustAtoi(v string) int {
	n, _ := strconv.Atoi(v)
	return n
}
