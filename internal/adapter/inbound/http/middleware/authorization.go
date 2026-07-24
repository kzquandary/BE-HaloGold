package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// RequireRole allows a request to continue only when the authenticated role is included in the supplied role set.
func RequireRole(allowed ...valueobject.Role) gin.HandlerFunc {
	allowedRoles := make(map[string]struct{}, len(allowed))
	for _, role := range allowed {
		allowedRoles[string(role)] = struct{}{}
	}
	return func(c *gin.Context) {
		value, exists := c.Get(ContextRole)
		role, valid := value.(string)
		if !exists || !valid || role == "" {
			response.Failure(c, http.StatusUnauthorized, string(apperror.CodeUnauthorized), "authentication is required", nil)
			c.Abort()
			return
		}
		if _, ok := allowedRoles[role]; !ok {
			response.Failure(c, http.StatusForbidden, string(apperror.CodeForbidden), "insufficient permission", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// UserID retrieves the authenticated user identifier previously stored by Authentication middleware.
func UserID(c *gin.Context) (int64, bool) {
	value, exists := c.Get(ContextUserID)
	if !exists {
		return 0, false
	}
	userID, ok := value.(int64)
	return userID, ok
}
