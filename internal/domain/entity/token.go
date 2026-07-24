package entity

import (
	"time"

	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// TokenClaims is a framework-independent domain entity used by HaloGold business rules.
type TokenClaims struct {
	UserID    int64
	Role      valueobject.Role
	TokenType string
	JTI       string
	ExpiresAt time.Time
}

// TokenPair is a framework-independent domain entity used by HaloGold business rules.
type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	TokenType        string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	RefreshJTI       string
}
