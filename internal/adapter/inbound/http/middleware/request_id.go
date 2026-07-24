package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/halogold/halogold-backend/internal/platform/requestctx"
)

const (
	// RequestIDHeader is the HTTP header used to accept and return correlation IDs.
	RequestIDHeader = "X-Request-ID"
	// ContextUserID is the Gin context key populated after successful authentication.
	ContextUserID = "authenticated_user_id"
	// ContextRole is the Gin context key populated with the authenticated role.
	ContextRole = "authenticated_role"
)

// RequestID accepts a caller-provided correlation ID or generates a UUID, then
// stores it in the response header and standard request context for downstream logs.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(RequestIDHeader))
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Header(RequestIDHeader, requestID)
		ctx := requestctx.WithRequestID(c.Request.Context(), requestID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
