// Package migrations embeds versioned PostgreSQL, SQLite and MySQL SQL migration files.
package migrations

import "embed"

// VersionedFS embeds PostgreSQL versioned migration SQL files.
//
//go:embed versioned/*.sql
var VersionedFS embed.FS

// SQLiteFS embeds SQLite migration SQL files.
//
//go:embed sqlite/*.sql
var SQLiteFS embed.FS

// MySQLFS embeds MySQL/GoldenDB migration SQL files (baseline schema).
//
//go:embed mysql/*.sql
var MySQLFS embed.FS
