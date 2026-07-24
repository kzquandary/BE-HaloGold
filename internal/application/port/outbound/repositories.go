package outbound

import (
	"context"
	"time"

	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// UserRepository defines persistence operations required by authentication and seed use cases.
type UserRepository interface {
	// Create persists a new user and writes generated fields back to the entity.
	Create(context.Context, *entity.User) error
	// FindByEmail returns a user by normalized email.
	FindByEmail(context.Context, string) (entity.User, error)
	// FindByID returns a user by stable identifier.
	FindByID(context.Context, int64) (entity.User, error)
}

// GoldPriceRepository defines persistence operations for the internal price source.
type GoldPriceRepository interface {
	// GetActive returns the single currently effective gold price.
	GetActive(context.Context) (entity.GoldPrice, error)
	// ReplaceActive atomically deactivates the old price and inserts the replacement.
	ReplaceActive(context.Context, *entity.GoldPrice) error
}

// TransactionRepository defines ledger persistence and balance-query operations.
type TransactionRepository interface {
	// Create persists a transaction and writes generated fields back to the entity.
	Create(context.Context, *entity.Transaction) error
	// GetBalance calculates a user's current gold balance and may lock it for sale processing.
	GetBalance(context.Context, int64, bool) (valueobject.Gram, error)
	// ListByUser returns paginated ledger rows and their total count for one user.
	ListByUser(context.Context, int64, int, int) ([]entity.Transaction, int64, error)
	// ListAll returns paginated ledger rows and their total count for all users.
	ListAll(context.Context, int, int) ([]entity.Transaction, int64, error)
}

// TransactionUnitOfWork defines an atomic boundary for transaction-ledger workflows.
type TransactionUnitOfWork interface {
	// WithinTransaction executes the callback with a transaction-bound repository and commits only on success.
	WithinTransaction(context.Context, func(TransactionRepository) error) error
}

// RefreshTokenRepository defines persistence operations for hashed refresh-token sessions.
type RefreshTokenRepository interface {
	// Create persists a new refresh-token hash and metadata.
	Create(context.Context, *entity.RefreshToken) error
	// FindActiveByHash returns an unrevoked refresh-token record by hash.
	FindActiveByHash(context.Context, string) (entity.RefreshToken, error)
	// Rotate atomically revokes the old token and creates its replacement.
	Rotate(context.Context, string, *entity.RefreshToken, time.Time) error
	// Revoke marks a refresh token as revoked.
	Revoke(context.Context, string, time.Time) error
}

// AuthUnitOfWork defines the atomic registration boundary across user and refresh-token repositories.
type AuthUnitOfWork interface {
	// WithinRegistration commits user creation and initial refresh-token creation together.
	WithinRegistration(context.Context, func(UserRepository, RefreshTokenRepository) error) error
}
