package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/service"
	idto "go-commerce/internal/interfaces/http/dto"
	"go-commerce/internal/interfaces/http/response"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetMe godoc
// @Summary Get current user
// @Description Retrieve authenticated user profile
// @Tags User
// @Produce json
// @Security BearerAuth
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 404 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /users/me [get]
func (h *UserHandler) GetMe(c *gin.Context) {
	res, err := h.svc.GetMe(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res, nil)
}

// UpdateMe godoc
// @Summary Update current user
// @Description Update authenticated user profile
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SwaggerUpdateProfileRequest true "Profile update payload"
// @Success 200 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /users/me [patch]
func (h *UserHandler) UpdateMe(c *gin.Context) {
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if err := h.svc.UpdateMe(c.Request.Context(), req); err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "profile updated"}, nil)
}

// ListUsers godoc
// @Summary List users
// @Description List users with optional role filter (admin only)
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param size query int false "Page size"
// @Param role query string false "Role filter"
// @Success 200 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /admin/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	var q idto.ListUsersQuery
	_ = c.ShouldBindQuery(&q)
	if q.Page == 0 {
		if v := c.Query("page"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				q.Page = n
			}
		}
	}
	if q.Size == 0 {
		if v := c.Query("size"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				q.Size = n
			}
		}
	}
	users, meta, err := h.svc.ListUsers(c.Request.Context(), q.Page, q.Size, q.Role)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, users, meta)
}

// CreateSeller godoc
// @Summary Create seller
// @Description Create a seller user (admin only)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SwaggerCreateSellerRequest true "Seller payload"
// @Success 201 {object} SwaggerEnvelope
// @Failure 400 {object} SwaggerEnvelope
// @Failure 401 {object} SwaggerEnvelope
// @Failure 403 {object} SwaggerEnvelope
// @Failure 500 {object} SwaggerEnvelope
// @Router /admin/users/sellers [post]
func (h *UserHandler) CreateSeller(c *gin.Context) {
	var req dto.CreateSellerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.svc.CreateSeller(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res, nil)
}
