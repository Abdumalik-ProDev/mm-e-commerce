package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/service"
	"go-commerce/internal/interfaces/http/response"
)

type AuthHandler struct {
	auth service.AuthService
}

func NewAuthHandler(auth service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Register godoc
// @Summary Register account
// @Description Register a new customer or seller account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body SwaggerRegisterRequest true "Registration payload"
// @Success 201 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 409 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.auth.Register(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res, nil)
}

// Login godoc
// @Summary Login
// @Description Authenticate user and return access and refresh tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body SwaggerLoginRequest true "Login payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.auth.Login(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}

// Refresh godoc
// @Summary Refresh token
// @Description Rotate refresh token and return new access/refresh pair
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body SwaggerRefreshRequest true "Refresh token payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.auth.Refresh(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}

// Logout godoc
// @Summary Logout
// @Description Revoke refresh token session
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body SwaggerRefreshRequest true "Refresh token payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "logged out"}, nil)
}
