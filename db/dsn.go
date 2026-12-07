package db

import (
	"net/url"
	"strconv"
	"strings"
)

// dsnValueEscaper escapes the two characters that are special inside a
// single-quoted libpq keyword/value connection string.
var dsnValueEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

// quoteDSNValue quotes v for a libpq keyword/value connection string, so a
// value containing spaces, quotes or backslashes stays one value.
func quoteDSNValue(v string) string {
	return "'" + dsnValueEscaper.Replace(v) + "'"
}

// PostgresKeywordDSN builds a libpq keyword/value connection string, as
// NewDBFromConfig does from the database.* settings. Every value is quoted
// and escaped, so a password or database name with spaces, quotes or
// backslashes stays one value. An empty password is omitted so PGPASSWORD
// or a pgpass file can supply it.
func PostgresKeywordDSN(host string, port int, user, password, name, sslmode string) string {
	parts := []string{
		"host=" + quoteDSNValue(host),
		"port=" + quoteDSNValue(strconv.Itoa(port)),
		"user=" + quoteDSNValue(user),
	}
	if password != "" {
		parts = append(parts, "password="+quoteDSNValue(password))
	}
	parts = append(parts,
		"dbname="+quoteDSNValue(name),
		"sslmode="+quoteDSNValue(sslmode),
	)
	return strings.Join(parts, " ")
}

// DetectDriverFromDSN returns "postgres" or "sqlite3".
// Rules, applied in order:
//
//	a. trimmed dsn starts with "postgres://" or "postgresql://" -> "postgres"
//	b. starts with "file:" OR equals ":memory:" OR starts with ":memory:" -> "sqlite3"
//	c. strip any "?query" part; if the remaining path ends with ".db", ".sqlite" or ".sqlite3" (case-insensitive) -> "sqlite3"
//	d. split on whitespace; if ANY whole field has prefix "host=", "dbname=", "user=", "sslmode=" or "port=" -> "postgres"
//	e. otherwise -> "postgres"
func DetectDriverFromDSN(dsn string) string {
	trimmed := strings.TrimSpace(dsn)

	// a. trimmed dsn starts with "postgres://" or "postgresql://" -> "postgres"
	if strings.HasPrefix(trimmed, "postgres://") || strings.HasPrefix(trimmed, "postgresql://") {
		return "postgres"
	}

	// b. starts with "file:" OR equals ":memory:" OR starts with ":memory:" -> "sqlite3"
	if strings.HasPrefix(trimmed, "file:") || strings.HasPrefix(trimmed, ":memory:") {
		return "sqlite3"
	}

	// c. strip any "?query" part; if the remaining path ends with ".db", ".sqlite" or ".sqlite3" (case-insensitive) -> "sqlite3"
	pathPart := trimmed
	if idx := strings.Index(pathPart, "?"); idx != -1 {
		pathPart = pathPart[:idx]
	}
	lowerPath := strings.ToLower(pathPart)
	if strings.HasSuffix(lowerPath, ".db") || strings.HasSuffix(lowerPath, ".sqlite") || strings.HasSuffix(lowerPath, ".sqlite3") {
		return "sqlite3"
	}

	// d. split on whitespace; if ANY whole field has prefix "host=", "dbname=", "user=", "sslmode=" or "port=" -> "postgres"
	for _, field := range strings.Fields(trimmed) {
		if strings.HasPrefix(field, "host=") ||
			strings.HasPrefix(field, "dbname=") ||
			strings.HasPrefix(field, "user=") ||
			strings.HasPrefix(field, "sslmode=") ||
			strings.HasPrefix(field, "port=") {
			return "postgres"
		}
	}

	// e. otherwise -> "postgres"
	return "postgres"
}

// ensureSQLiteForeignKeys enforces _foreign_keys=1 on a SQLite DSN so
// mattn/go-sqlite3 runs PRAGMA foreign_keys=ON on every pooled connection.
// An explicit non-empty _foreign_keys or _fk value is respected; present-but-empty
// values are replaced or dropped (rebuilding the query with net/url without
// duplicates) so mattn/go-sqlite3 never silently leaves foreign keys disabled.
// A DSN starting with "?" is normalized to "file:" + dsn to match SQLite's
// empty-path URI behavior.
func ensureSQLiteForeignKeys(dsn string) string {
	if dsn == "" {
		return "file:?_foreign_keys=1"
	}
	if strings.HasPrefix(dsn, "?") {
		dsn = "file:" + dsn
	}

	pos := strings.IndexByte(dsn, '?')
	if pos == -1 {
		return dsn + "?_foreign_keys=1"
	}

	params, err := url.ParseQuery(dsn[pos+1:])
	if err != nil {
		return dsn
	}

	hasLong := params.Has("_foreign_keys")
	hasShort := params.Has("_fk")
	longNonEmpty := params.Get("_foreign_keys") != ""
	shortNonEmpty := params.Get("_fk") != ""

	switch {
	case !hasLong && !hasShort:
		if strings.HasSuffix(dsn, "?") || strings.HasSuffix(dsn, "&") {
			return dsn + "_foreign_keys=1"
		}
		return dsn + "&_foreign_keys=1"
	case longNonEmpty && (!hasShort || shortNonEmpty):
		return dsn
	case shortNonEmpty && !hasLong:
		return dsn
	case longNonEmpty && hasShort && !shortNonEmpty:
		params.Del("_fk")
		return dsn[:pos+1] + params.Encode()
	case shortNonEmpty && hasLong && !longNonEmpty:
		params.Del("_foreign_keys")
		return dsn[:pos+1] + params.Encode()
	default:
		if hasLong && hasShort {
			params.Del("_fk")
			params.Set("_foreign_keys", "1")
		} else if hasLong {
			params.Set("_foreign_keys", "1")
		} else {
			params.Set("_fk", "1")
		}
		return dsn[:pos+1] + params.Encode()
	}
}
