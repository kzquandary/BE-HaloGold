package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/platform/requestctx"
)

// Authentication parses a Bearer access token, stores the authenticated principal in Gin and request context, and rejects invalid credentials.
func Authentication(tokens outbound.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.Failure(c, http.StatusUnauthorized, string(apperror.CodeUnauthorized), "bearer access token is required", nil)
			c.Abort()
			return
		}
		claims, err := tokens.ParseAccessToken(strings.TrimSpace(parts[1]))
		if err != nil {
			response.Failure(c, http.StatusUnauthorized, string(apperror.CodeInvalidToken), "invalid or expired access token", nil)
			c.Abort()
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, string(claims.Role))
		ctx := requestctx.WithUser(c.Request.Context(), claims.UserID, string(claims.Role))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
