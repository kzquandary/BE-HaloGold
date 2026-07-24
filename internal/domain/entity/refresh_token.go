package entity

import "time"

// RefreshToken is a framework-independent domain entity used by HaloGold business rules.
type RefreshToken struct {
	ID        int64
	UserID    int64
	TokenHash string
	JTI       string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

// IsRevoked reports whether the refresh token has a revocation timestamp.
func (t RefreshToken) IsRevoked() bool { return t.RevokedAt != nil }

// IsExpired reports whether the refresh token has reached or passed its expiry time.
func (t RefreshToken) IsExpired(now time.Time) bool { return !now.Before(t.ExpiresAt) }
