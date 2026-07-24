package postgres

import (
	"context"
	"errors"

	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// dbtx is the minimal pgx contract shared by connection pools and transactions.
// Using this private interface lets one repository implementation operate both
// inside and outside a PostgreSQL transaction.
type dbtx interface {
	// Exec executes a statement that does not return rows.
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	// Query executes a statement that returns multiple rows.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	// QueryRow executes a statement expected to return at most one row.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// mapNotFound translates pgx.ErrNoRows into the transport-independent
// application not-found error while preserving all other causes.
func mapNotFound(err error, message string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.New(apperror.CodeNotFound, message)
	}
	return err
}

// isUniqueViolation reports whether PostgreSQL returned SQLSTATE 23505.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
