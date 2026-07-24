package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
)

// DatabasePinger is the minimal database capability required by the health handler.
type DatabasePinger interface {
	// Ping verifies that the database dependency can answer within the request context.
	Ping(context.Context) error
}

// HealthHandler exposes liveness/readiness information without depending on a
// concrete PostgreSQL pool type.
type HealthHandler struct {
	database DatabasePinger
	version  string
}

// NewHealthHandler creates a health handler with a database pinger and build version.
func NewHealthHandler(database DatabasePinger, version string) *HealthHandler {
	return &HealthHandler{database: database, version: version}
}

// Health handles GET /health. It performs a bounded database ping and returns
// HTTP 200 when ready or HTTP 503 when PostgreSQL is unavailable.
func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.database.Ping(ctx); err != nil {
		response.Failure(c, http.StatusServiceUnavailable, string(apperror.CodeInternal), "service is not ready", map[string]any{"database": "unavailable"})
		return
	}
	response.Success(c, http.StatusOK, "service is healthy", response.HealthData{
		Status: "ok", Database: "connected", Version: h.version,
	})
}
