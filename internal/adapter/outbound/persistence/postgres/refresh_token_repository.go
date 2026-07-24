package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/jackc/pgx/v5"
)

// RefreshTokenRepository implements hashed refresh-token session persistence
// with pgx-compatible SQL.
type RefreshTokenRepository struct{ db dbtx }

// NewRefreshTokenRepository creates a repository that can use a pool or transaction.
func NewRefreshTokenRepository(db dbtx) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

// Create inserts a refresh-token hash and writes generated fields back to the entity.
func (r *RefreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	const query = `
		INSERT INTO refresh_tokens (user_id, token_hash, jti, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	return r.db.QueryRow(ctx, query,
		token.UserID, token.TokenHash, token.JTI, token.ExpiresAt,
	).Scan(&token.ID, &token.CreatedAt)
}

// FindActiveByHash returns an unrevoked, unexpired refresh-token session by hash.
func (r *RefreshTokenRepository) FindActiveByHash(ctx context.Context, hash string) (entity.RefreshToken, error) {
	const query = `
		SELECT id, user_id, token_hash, jti::text, expires_at, revoked_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()`
	var token entity.RefreshToken
	err := r.db.QueryRow(ctx, query, hash).Scan(
		&token.ID, &token.UserID, &token.TokenHash, &token.JTI,
		&token.ExpiresAt, &token.RevokedAt, &token.CreatedAt,
	)
	if err != nil {
		return entity.RefreshToken{}, mapNotFound(err, "refresh token not found")
	}
	return token, nil
}

// Rotate atomically revokes the presented token and inserts its replacement.
// The CTE returns no row when another request already consumed the old token.
func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldHash string,
	replacement *entity.RefreshToken,
	revokedAt time.Time,
) error {
	const query = `
		WITH revoked AS (
			UPDATE refresh_tokens
			SET revoked_at = $2
			WHERE token_hash = $1
			  AND revoked_at IS NULL
			  AND expires_at > NOW()
			RETURNING user_id
		)
		INSERT INTO refresh_tokens (user_id, token_hash, jti, expires_at)
		SELECT user_id, $3, $4, $5
		FROM revoked
		RETURNING id, user_id, created_at`
	err := r.db.QueryRow(
		ctx, query, oldHash, revokedAt,
		replacement.TokenHash, replacement.JTI, replacement.ExpiresAt,
	).Scan(&replacement.ID, &replacement.UserID, &replacement.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.New(apperror.CodeRefreshTokenRevoked, "refresh token has already been revoked")
	}
	return err
}

// Revoke marks one active refresh-token session as revoked.
func (r *RefreshTokenRepository) Revoke(ctx context.Context, hash string, revokedAt time.Time) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $2 WHERE token_hash = $1 AND revoked_at IS NULL`,
		hash, revokedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperror.New(apperror.CodeNotFound, "refresh token not found")
	}
	return nil
}
