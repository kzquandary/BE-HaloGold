package migrations

import "embed"

// Files contains all database migration scripts.
//
//go:embed *.sql
var Files embed.FS
