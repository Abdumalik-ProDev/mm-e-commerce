package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/domain/common"
	"go-commerce/internal/interfaces/http/response"
)

func RequireRoles(roles ...common.Role) gin.HandlerFunc {
	allowed := make(map[common.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		roleValue, ok := c.Get(ContextRole)
		if !ok {
			response.Failure(c, http.StatusUnauthorized, "UNAUTHENTICATED", "missing role")
			c.Abort()
			return
		}
		role := common.Role(roleValue.(string))
		if _, exists := allowed[role]; !exists {
			response.Failure(c, http.StatusForbidden, "FORBIDDEN", "insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}
