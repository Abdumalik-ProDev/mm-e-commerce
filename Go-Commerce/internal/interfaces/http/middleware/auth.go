package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/ports"
	"go-commerce/internal/application/service"
	"go-commerce/internal/interfaces/http/response"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "role"
)

func Auth(tokenMgr ports.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Failure(c, http.StatusUnauthorized, "UNAUTHENTICATED", "missing Authorization header")
			c.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Failure(c, http.StatusUnauthorized, "UNAUTHENTICATED", "invalid Authorization header")
			c.Abort()
			return
		}
		claims, err := tokenMgr.ParseToken(parts[1])
		if err != nil {
			response.Failure(c, http.StatusUnauthorized, "UNAUTHENTICATED", "invalid token")
			c.Abort()
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, string(claims.Role))
		ctx := service.WithActor(c.Request.Context(), service.Actor{UserID: claims.UserID, Role: claims.Role})
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
