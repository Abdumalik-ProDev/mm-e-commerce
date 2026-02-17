package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/domain/common"
	"go-commerce/internal/interfaces/http/response"
)

func handleError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	appErr, ok := err.(*common.AppError)
	if !ok {
		response.Failure(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	status := http.StatusInternalServerError
	switch appErr.Code {
	case common.CodeValidation:
		status = http.StatusBadRequest
	case common.CodeUnauthorized, common.CodeUnauthenticated:
		status = http.StatusUnauthorized
	case common.CodeForbidden:
		status = http.StatusForbidden
	case common.CodeNotFound:
		status = http.StatusNotFound
	case common.CodeConflict:
		status = http.StatusConflict
	}
	response.Failure(c, status, string(appErr.Code), appErr.Message)
}
