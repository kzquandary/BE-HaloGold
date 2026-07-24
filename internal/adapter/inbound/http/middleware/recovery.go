package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
)

// Recovery catches panics, logs the recovered value with request metadata, and returns a standardized internal-error response.
func Recovery(logger outbound.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error(c.Request.Context(), "panic recovered", fmt.Errorf("%v", recovered), map[string]any{
					"method": c.Request.Method, "path": c.Request.URL.Path,
				})
				c.Abort()
				if !c.Writer.Written() {
					response.Failure(c, http.StatusInternalServerError, string(apperror.CodeInternal), "an internal server error occurred", nil)
				}
			}
		}()
		c.Next()
	}
}
