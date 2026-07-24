package postgres

import (
	"context"

	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AuthUnitOfWork implements the atomic registration boundary with PostgreSQL.
type AuthUnitOfWork struct{ pool *pgxpool.Pool }

// NewAuthUnitOfWork creates a registration unit of work backed by a pgx pool.
func NewAuthUnitOfWork(pool *pgxpool.Pool) *AuthUnitOfWork {
	return &AuthUnitOfWork{pool: pool}
}

// WithinRegistration runs user and refresh-token persistence in one serializable
// transaction. Returning an error from the callback causes a rollback.
func (u *AuthUnitOfWork) WithinRegistration(
	ctx context.Context,
	fn func(outbound.UserRepository, outbound.RefreshTokenRepository) error,
) error {
	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(NewUserRepository(tx), NewRefreshTokenRepository(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
