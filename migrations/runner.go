package migrations

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// migrationLockID defines the package-level const used by this implementation.
const migrationLockID int64 = 804516773

// migrationPattern defines the package-level var used by this implementation.
var migrationPattern = regexp.MustCompile(`^(\d+)_([a-zA-Z0-9_]+)\.(up|down)\.sql$`)

// migration represents migration within this package.
type migration struct {
	Version  int64
	Name     string
	UpFile   string
	DownFile string
}

// Runner represents runner within this package.
type Runner struct{ pool *pgxpool.Pool }

// NewRunner constructs and returns the configured runner.
func NewRunner(pool *pgxpool.Pool) *Runner { return &Runner{pool: pool} }

// Version returns the latest applied migration version. This runner records a
// migration only after its SQL transaction commits, so it never exposes a
// dirty state; the boolean is kept for compatibility with the CLI output.
func (r *Runner) Version(ctx context.Context) (int64, bool, error) {
	if err := r.ensureTable(ctx); err != nil {
		return 0, false, err
	}

	var version int64
	if err := r.pool.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&version); err != nil {
		return 0, false, err
	}
	return version, false, nil
}

// Up applies all pending embedded SQL migrations and tolerates an already-current schema.
func (r *Runner) Up(ctx context.Context) error {
	if err := r.ensureTable(ctx); err != nil {
		return err
	}
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return err
	}
	defer func() { _, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID) }()

	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	applied, err := r.appliedVersions(ctx, conn)
	if err != nil {
		return err
	}
	for _, item := range migrations {
		if applied[item.Version] {
			continue
		}
		sqlBytes, err := Files.ReadFile(item.UpFile)
		if err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %d_%s: %w", item.Version, item.Name, err)
		}
		if _, err = tx.Exec(ctx, `INSERT INTO schema_migrations (version, name) VALUES ($1, $2)`, item.Version, item.Name); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %d_%s: %w", item.Version, item.Name, err)
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Down rolls back the requested number of embedded SQL migrations.
func (r *Runner) Down(ctx context.Context, steps int) error {
	if steps < 1 {
		return fmt.Errorf("down steps must be at least 1")
	}
	if err := r.ensureTable(ctx); err != nil {
		return err
	}
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return err
	}
	defer func() { _, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID) }()

	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	byVersion := make(map[int64]migration, len(migrations))
	for _, item := range migrations {
		byVersion[item.Version] = item
	}
	rows, err := conn.Query(ctx, `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT $1`, steps)
	if err != nil {
		return err
	}
	var versions []int64
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			rows.Close()
			return err
		}
		versions = append(versions, version)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, version := range versions {
		item, ok := byVersion[version]
		if !ok || item.DownFile == "" {
			return fmt.Errorf("down migration for version %d is missing", version)
		}
		sqlBytes, err := Files.ReadFile(item.DownFile)
		if err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("rollback migration %d_%s: %w", item.Version, item.Name, err)
		}
		if _, err = tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version = $1`, version); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// ensureTable performs the ensure table operation for this receiver while preserving the package boundary.
func (r *Runner) ensureTable(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`)
	return err
}

// appliedVersions performs the applied versions operation for this receiver while preserving the package boundary.
func (r *Runner) appliedVersions(ctx context.Context, conn *pgxpool.Conn) (map[int64]bool, error) {
	rows, err := conn.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[int64]bool{}
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		result[version] = true
	}
	return result, rows.Err()
}

// loadMigrations performs the load migrations operation used by this package.
func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(Files, ".")
	if err != nil {
		return nil, err
	}
	byVersion := map[int64]*migration{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		match := migrationPattern.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		version, err := strconv.ParseInt(strings.TrimLeft(match[1], "0"), 10, 64)
		if err != nil {
			if strings.Trim(match[1], "0") == "" {
				version = 0
			} else {
				return nil, err
			}
		}
		item := byVersion[version]
		if item == nil {
			item = &migration{Version: version, Name: match[2]}
			byVersion[version] = item
		}
		if item.Name != match[2] {
			return nil, fmt.Errorf("migration version %d has inconsistent names", version)
		}
		if match[3] == "up" {
			item.UpFile = entry.Name()
		} else {
			item.DownFile = entry.Name()
		}
	}
	result := make([]migration, 0, len(byVersion))
	for _, item := range byVersion {
		if item.UpFile == "" {
			return nil, fmt.Errorf("up migration for version %d is missing", item.Version)
		}
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Version < result[j].Version })
	return result, nil
}
