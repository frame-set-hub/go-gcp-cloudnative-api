package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORS(allowOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowed := ""
		for _, o := range allowOrigins {
			if o == "*" {
				allowed = origin
				break
			}
			if origin != "" && o == origin {
				allowed = origin
				break
			}
		}
		if allowed == "" && origin != "" && len(allowOrigins) > 0 {
			for _, o := range allowOrigins {
				if strings.HasPrefix(o, "http://localhost") && strings.HasPrefix(origin, "http://localhost") {
					allowed = origin
					break
				}
			}
		}
		if allowed != "" {
			c.Header("Access-Control-Allow-Origin", allowed)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
