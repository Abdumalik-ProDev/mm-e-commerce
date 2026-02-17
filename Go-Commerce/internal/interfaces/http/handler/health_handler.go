package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	httpdto "go-commerce/internal/interfaces/http/dto"
	"go-commerce/internal/interfaces/http/response"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Live godoc
// @Summary Liveness check
// @Description Returns service liveness status
// @Tags Health
// @Produce json
// @Success 200 {object} SwaggerEnvelope
// @Router /health/live [get]
func (h *HealthHandler) Live(c *gin.Context) {
	response.Success(c, http.StatusOK, httpdto.HealthResponse{Status: "ok"}, nil)
}

// Ready godoc
// @Summary Readiness check
// @Description Returns service readiness status
// @Tags Health
// @Produce json
// @Success 200 {object} SwaggerEnvelope
// @Router /health/ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	response.Success(c, http.StatusOK, httpdto.HealthResponse{Status: "ok"}, nil)
}
