package postgres

import (
	"context"

	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
)

// UserRepository implements the user persistence port with pgx-compatible SQL.
type UserRepository struct{ db dbtx }

// NewUserRepository creates a user repository that can use either a pool or an active transaction.
func NewUserRepository(db dbtx) *UserRepository { return &UserRepository{db: db} }

// Create inserts a user and writes the generated ID and timestamps back to the entity.
func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
	const query = `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, user.Name, user.Email, user.PasswordHash, user.Role).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if isUniqueViolation(err) {
		return apperror.New(apperror.CodeConflict, "email is already registered")
	}
	return err
}

// FindByEmail loads a user by normalized email and maps a missing row to NOT_FOUND.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (entity.User, error) {
	const query = `
		SELECT id, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE email = $1`
	var user entity.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Role,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return entity.User{}, mapNotFound(err, "user not found")
	}
	return user, nil
}

// FindByID loads a user by stable identifier and maps a missing row to NOT_FOUND.
func (r *UserRepository) FindByID(ctx context.Context, id int64) (entity.User, error) {
	const query = `
		SELECT id, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE id = $1`
	var user entity.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Role,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return entity.User{}, mapNotFound(err, "user not found")
	}
	return user, nil
}
