package repository

import (
	"github.com/Tencent/WeKnora/internal/database/dialect"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// insertDoNothing builds clauses for an insert that silently skips duplicate-key
// rows; see dialect.InsertDoNothingClauses for the MySQL/GoldenDB RowsAffected
// rationale.
func insertDoNothing(db *gorm.DB, columns []clause.Column) []clause.Expression {
	return dialect.InsertDoNothingClauses(db, columns)
}

// jsonTextExpr returns a SQL expression that extracts a top-level JSON key as
// unquoted text for the active dialect:
//
//	Postgres: col->>'key'
//	SQLite:   json_extract(col, '$.key')
//	MySQL:    JSON_UNQUOTE(JSON_EXTRACT(col, '$.key'))
func jsonTextExpr(db *gorm.DB, column, key string) string {
	switch {
	case dialect.IsPostgres(db):
		return column + "->>'" + key + "'"
	case dialect.IsMySQL(db):
		return "JSON_UNQUOTE(JSON_EXTRACT(" + column + ", '$." + key + "'))"
	default:
		return "json_extract(" + column + ", '$." + key + "')"
	}
}

// jsonExtractExpr returns the raw JSON value for a dotted JSON path.
func jsonExtractExpr(db *gorm.DB, column, path string) string {
	if dialect.IsPostgres(db) {
		// Postgres has no dotted ->> path; chain -> operators.
		parts := splitDot(path)
		if len(parts) == 0 {
			return column
		}
		expr := column
		for i, p := range parts {
			if i == len(parts)-1 {
				expr += "->>'" + p + "'"
			} else {
				expr += "->'" + p + "'"
			}
		}
		return expr
	}
	if dialect.IsMySQL(db) {
		return "JSON_UNQUOTE(JSON_EXTRACT(" + column + ", '$." + path + "'))"
	}
	return "json_extract(" + column + ", '$." + path + "')"
}

func splitDot(path string) []string {
	var parts []string
	cur := ""
	for i := 0; i < len(path); i++ {
		if path[i] == '.' {
			if cur != "" {
				parts = append(parts, cur)
			}
			cur = ""
			continue
		}
		cur += string(path[i])
	}
	if cur != "" {
		parts = append(parts, cur)
	}
	return parts
}

// likeExpr builds a case-insensitive LIKE predicate for the dialect.
// Postgres uses ILIKE; SQLite/MySQL fold both sides with LOWER() because
// MySQL runs with utf8mb4_bin (case-sensitive) on GoldenDB.
func likeExpr(db *gorm.DB, column string) string {
	if dialect.IsPostgres(db) {
		return column + " ILIKE ? ESCAPE ?"
	}
	return "LOWER(" + column + ") LIKE LOWER(?) ESCAPE ?"
}

func randomOrder(db *gorm.DB) string {
	if dialect.IsMySQL(db) {
		return "RAND()"
	}
	return "RANDOM()"
}

func isPostgres(db *gorm.DB) bool {
	return dialect.IsPostgres(db)
}

func isMySQL(db *gorm.DB) bool {
	return dialect.IsMySQL(db)
}

func isSQLite(db *gorm.DB) bool {
	return dialect.IsSQLite(db)
}
