// Package dialect provides lightweight GORM SQL dialect detection helpers.
package dialect

import "gorm.io/gorm"

const (
	// Postgres is the GORM dialector name for PostgreSQL.
	Postgres = "postgres"
	// SQLite is the GORM dialector name for SQLite.
	SQLite = "sqlite"
	// MySQL is the GORM dialector name for MySQL-compatible databases
	// (MySQL 8.0 and GoldenDB 6.1).
	MySQL = "mysql"
)

// Name returns the active GORM dialector name ("postgres", "sqlite", ...),
// or an empty string if db or its dialector is nil.
func Name(db *gorm.DB) string {
	if db == nil || db.Config == nil || db.Dialector == nil {
		return ""
	}
	return db.Name()
}

// IsPostgres reports whether db uses the PostgreSQL GORM dialector.
func IsPostgres(db *gorm.DB) bool {
	return Name(db) == Postgres
}

// IsSQLite reports whether db uses the SQLite GORM dialector.
func IsSQLite(db *gorm.DB) bool {
	return Name(db) == SQLite
}

// IsMySQL reports whether db uses the MySQL-compatible GORM dialector.
func IsMySQL(db *gorm.DB) bool {
	return Name(db) == MySQL
}
