package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
)

// RequestLogger measures request latency and emits one structured completion log containing correlation, route, status, and principal fields.
func RequestLogger(logger outbound.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		fields := map[string]any{
			"method":        c.Request.Method,
			"path":          path,
			"status_code":   c.Writer.Status(),
			"latency_ms":    time.Since(started).Milliseconds(),
			"client_ip":     c.ClientIP(),
			"response_size": c.Writer.Size(),
		}
		if value, exists := c.Get(ContextUserID); exists {
			fields["user_id"] = value
		}
		if len(c.Errors) > 0 {
			fields["error_count"] = len(c.Errors)
		}
		if c.Writer.Status() >= 500 {
			var requestErr error
			if len(c.Errors) > 0 {
				requestErr = c.Errors.Last().Err
			}
			logger.Error(c.Request.Context(), "request completed with server error", requestErr, fields)
		} else if c.Writer.Status() >= 400 {
			logger.Warn(c.Request.Context(), "request completed with client error", fields)
		} else {
			logger.Info(c.Request.Context(), "request completed", fields)
		}
	}
}
