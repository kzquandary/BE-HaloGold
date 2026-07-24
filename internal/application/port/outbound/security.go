package outbound

import (
	"context"

	"github.com/halogold/halogold-backend/internal/domain/entity"
)

// PasswordHasher defines password protection required by authentication use cases.
type PasswordHasher interface {
	// Hash derives a one-way password hash suitable for storage.
	Hash(plain string) (string, error)
	// Compare verifies a plaintext password against its stored hash.
	Compare(hash, plain string) error
}

// TokenService defines token operations without exposing a JWT implementation to the application layer.
type TokenService interface {
	// GeneratePair creates access and refresh tokens for a user.
	GeneratePair(user entity.User) (entity.TokenPair, error)
	// ParseAccessToken validates an access token and returns its principal claims.
	ParseAccessToken(rawToken string) (entity.TokenClaims, error)
	// ParseRefreshToken validates a refresh token and returns its principal claims.
	ParseRefreshToken(rawToken string) (entity.TokenClaims, error)
}

// Logger defines structured, context-aware logging required by application and delivery layers.
type Logger interface {
	// Trace records highly detailed diagnostic events.
	Trace(context.Context, string, map[string]any)
	// Debug records development-oriented diagnostic events.
	Debug(context.Context, string, map[string]any)
	// Info records normal application lifecycle and business events.
	Info(context.Context, string, map[string]any)
	// Warn records rejected or degraded operations that do not crash the process.
	Warn(context.Context, string, map[string]any)
	// Error records failed operations together with their technical cause.
	Error(context.Context, string, error, map[string]any)
}
