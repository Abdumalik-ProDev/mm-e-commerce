package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/interfaces/http/response"
)

func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, rec interface{}) {
		logger.Error("panic recovered", "panic", rec)
		response.Failure(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	})
}
