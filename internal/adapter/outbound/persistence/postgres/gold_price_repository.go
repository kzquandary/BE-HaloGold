package postgres

import (
	"context"

	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GoldPriceRepository implements the outbound gold-price persistence port with
// PostgreSQL and guarantees that price replacement is atomic.
type GoldPriceRepository struct{ pool *pgxpool.Pool }

// NewGoldPriceRepository creates a PostgreSQL gold-price repository backed by
// the supplied connection pool.
func NewGoldPriceRepository(pool *pgxpool.Pool) *GoldPriceRepository {
	return &GoldPriceRepository{pool: pool}
}

// GetActive returns the most recently effective row marked as the active
// internal price. Missing data is translated into an application not-found error.
func (r *GoldPriceRepository) GetActive(ctx context.Context) (entity.GoldPrice, error) {
	const query = `
		SELECT id, buy_price, buyback_price, currency, unit, effective_at,
		       is_active, created_by, created_at
		FROM gold_prices
		WHERE is_active = TRUE AND effective_at <= NOW()
		ORDER BY effective_at DESC, id DESC
		LIMIT 1`

	var price entity.GoldPrice
	err := r.pool.QueryRow(ctx, query).Scan(
		&price.ID, &price.BuyPrice, &price.BuybackPrice, &price.Currency, &price.Unit,
		&price.EffectiveAt, &price.IsActive, &price.CreatedBy, &price.CreatedAt,
	)
	if err != nil {
		return entity.GoldPrice{}, mapNotFound(err, "active gold price not found")
	}
	return price, nil
}

// ReplaceActive serializes concurrent administrator updates, deactivates the
// previous row, inserts the replacement, and commits both changes atomically.
func (r *GoldPriceRepository) ReplaceActive(ctx context.Context, price *entity.GoldPrice) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize active-price changes so two administrators cannot both create an
	// active row or observe a partial deactivation/insertion sequence.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(451001)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE gold_prices SET is_active = FALSE WHERE is_active = TRUE`); err != nil {
		return err
	}

	const query = `
		INSERT INTO gold_prices
			(buy_price, buyback_price, currency, unit, effective_at, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, TRUE, $6)
		RETURNING id, created_at`
	if err := tx.QueryRow(ctx, query,
		price.BuyPrice, price.BuybackPrice, price.Currency, price.Unit, price.EffectiveAt, price.CreatedBy,
	).Scan(&price.ID, &price.CreatedAt); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	price.IsActive = true
	return nil
}
