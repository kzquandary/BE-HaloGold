package postgres

import (
	"context"

	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TransactionRepository implements the transaction ledger and balance-query
// persistence port with PostgreSQL.
type TransactionRepository struct{ db dbtx }

// NewTransactionRepository creates a repository that can use a pool or transaction.
func NewTransactionRepository(db dbtx) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create inserts a BUY or SELL ledger entry and writes generated fields back to the entity.
func (r *TransactionRepository) Create(ctx context.Context, transaction *entity.Transaction) error {
	const query = `
		INSERT INTO transactions (user_id, type, amount, gram, unit_price)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	return r.db.QueryRow(ctx, query,
		transaction.UserID, transaction.Type, transaction.Amount,
		transaction.Gram.String(), transaction.UnitPrice,
	).Scan(&transaction.ID, &transaction.CreatedAt)
}

// GetBalance calculates BUY grams minus SELL grams. When lock is true, a
// transaction-scoped advisory lock serializes concurrent sales for this user.
func (r *TransactionRepository) GetBalance(ctx context.Context, userID int64, lock bool) (valueobject.Gram, error) {
	if lock {
		if _, err := r.db.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, userID); err != nil {
			return 0, err
		}
	}
	const query = `
		SELECT COALESCE(SUM(CASE WHEN type = 'BUY' THEN gram ELSE -gram END), 0)::text
		FROM transactions
		WHERE user_id = $1`
	var gramText string
	if err := r.db.QueryRow(ctx, query, userID).Scan(&gramText); err != nil {
		return 0, err
	}
	return valueobject.ParseGram(gramText)
}

// ListByUser returns paginated rows and total count for one user's ledger.
func (r *TransactionRepository) ListByUser(
	ctx context.Context,
	userID int64,
	page int,
	limit int,
) ([]entity.Transaction, int64, error) {
	const query = `
		SELECT id, user_id, type, amount, gram::text, unit_price, created_at, COUNT(*) OVER()
		FROM transactions
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`
	return r.list(ctx, query, userID, limit, (page-1)*limit)
}

// ListAll returns paginated rows and total count across every user's ledger.
func (r *TransactionRepository) ListAll(ctx context.Context, page, limit int) ([]entity.Transaction, int64, error) {
	const query = `
		SELECT id, user_id, type, amount, gram::text, unit_price, created_at, COUNT(*) OVER()
		FROM transactions
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2`
	return r.list(ctx, query, limit, (page-1)*limit)
}

// list executes a ledger query, converts PostgreSQL numeric text into the
// fixed-point Gram value object, and returns the window-count total.
func (r *TransactionRepository) list(ctx context.Context, query string, args ...any) ([]entity.Transaction, int64, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Transaction, 0)
	var total int64
	for rows.Next() {
		var item entity.Transaction
		var gramText string
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.Type, &item.Amount,
			&gramText, &item.UnitPrice, &item.CreatedAt, &total,
		); err != nil {
			return nil, 0, err
		}
		item.Gram, err = valueobject.ParseGram(gramText)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// TransactionUnitOfWork implements the application transaction boundary with a pgx transaction.
type TransactionUnitOfWork struct{ pool *pgxpool.Pool }

// NewTransactionUnitOfWork creates a unit of work backed by the supplied pool.
func NewTransactionUnitOfWork(pool *pgxpool.Pool) *TransactionUnitOfWork {
	return &TransactionUnitOfWork{pool: pool}
}

// WithinTransaction runs the callback with a transaction-bound repository and
// commits only when the callback returns nil.
func (u *TransactionUnitOfWork) WithinTransaction(
	ctx context.Context,
	fn func(outbound.TransactionRepository) error,
) error {
	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(NewTransactionRepository(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
