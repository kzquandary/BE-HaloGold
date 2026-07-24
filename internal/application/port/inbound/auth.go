package inbound

import (
	"context"

	"github.com/halogold/halogold-backend/internal/domain/entity"
)

// RegisterCommand carries normalized registration input into the authentication use case.
type RegisterCommand struct{ Name, Email, Password string }

// LoginCommand carries login credentials into the authentication use case.
type LoginCommand struct{ Email, Password string }

// AuthResult groups the authenticated user with the newly issued token pair.
type AuthResult struct {
	User  entity.User
	Token entity.TokenPair
}

// AuthUseCase defines authentication operations exposed to inbound adapters.
type AuthUseCase interface {
	// Register creates a user and an initial authenticated session atomically.
	Register(context.Context, RegisterCommand) (AuthResult, error)
	// Login verifies credentials and creates a persisted authenticated session.
	Login(context.Context, LoginCommand) (AuthResult, error)
	// Refresh rotates a valid refresh token and returns a new token pair.
	Refresh(context.Context, string) (entity.TokenPair, error)
	// Logout revokes the supplied refresh token for the authenticated user.
	Logout(context.Context, int64, string) error
	// GetProfile returns the authenticated user's current profile.
	GetProfile(context.Context, int64) (entity.User, error)
}
