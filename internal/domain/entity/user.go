package entity

import (
	"time"

	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// User is a framework-independent domain entity used by HaloGold business rules.
type User struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	Role         valueobject.Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
