package response

import (
	"github.com/gin-gonic/gin"
)

type ErrBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorEnvelope struct {
	Error ErrBody `json:"error"`
}

func JSONError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorEnvelope{Error: ErrBody{Code: code, Message: message}})
}
