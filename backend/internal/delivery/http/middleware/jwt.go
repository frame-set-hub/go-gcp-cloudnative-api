package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
	"github.com/framest/go-gcp-cloudnative-api/backend/pkg/response"
)

const CtxUserIDKey = "userID"

func JWTAuth(jwt usecase.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(strings.ToLower(h), "bearer ") {
			response.JSONError(c, 401, "UNAUTHORIZED", "missing or invalid Authorization header")
			return
		}
		token := strings.TrimSpace(h[7:])
		uid, _, err := jwt.ValidateToken(token)
		if err != nil {
			response.JSONError(c, 401, "UNAUTHORIZED", "invalid or expired token")
			return
		}
		c.Set(CtxUserIDKey, uid)
		c.Next()
	}
}
