package response

import "github.com/gin-gonic/gin"

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Envelope struct {
	Data  interface{} `json:"data,omitempty"`
	Meta  interface{} `json:"meta,omitempty"`
	Error *ErrorBody  `json:"error,omitempty"`
}

func Success(c *gin.Context, status int, data interface{}, meta interface{}) {
	c.JSON(status, Envelope{Data: data, Meta: meta})
}

func Failure(c *gin.Context, status int, code, message string) {
	c.JSON(status, Envelope{Error: &ErrorBody{Code: code, Message: message}})
}
