// Package dialect provides lightweight GORM SQL dialect detection helpers.
package dialect

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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

// InsertDoNothingClauses returns GORM clauses for an INSERT that silently skips
// rows whose key already exists. PostgreSQL/SQLite use ON CONFLICT DO NOTHING,
// which reports RowsAffected=0 on conflict and 1 on insert. MySQL/GoldenDB use
// INSERT IGNORE: GORM's MySQL ON DUPLICATE KEY UPDATE reports RowsAffected=1
// for an existing row on GoldenDB (and on stock MySQL with clientFoundRows),
// while stock MySQL reports 0, so it cannot tell "inserted" from "already
// present". INSERT IGNORE reports RowsAffected=0 on duplicates on both.
// Callers that need the outcome should check RowsAffected; callers that ignore
// it can keep using clause.OnConflict{DoNothing: true} directly.
func InsertDoNothingClauses(db *gorm.DB, columns []clause.Column) []clause.Expression {
	if IsMySQL(db) {
		return []clause.Expression{clause.Insert{Modifier: "IGNORE"}}
	}
	return []clause.Expression{clause.OnConflict{Columns: columns, DoNothing: true}}
}
