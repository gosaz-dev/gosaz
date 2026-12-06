package parse

import (
	"regexp"
	"strings"
)

// dropColumnStatement matches ALTER TABLE .. DROP COLUMN by its structure,
// so a literal that merely contains "DROP COLUMN" (a default or a CHECK
// condition) does not turn an ADD COLUMN or ADD CONSTRAINT into a drop.
var dropColumnStatement = regexp.MustCompile(`(?is)^ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?(?:ONLY\s+)?\S+\s+DROP\s+COLUMN\b`)

// StatementKind represents the type of SQL statement
type StatementKind int

const (
	StmtUnknown StatementKind = iota
	StmtCreateTable
	StmtAlterTable
	StmtCreateIndex
	StmtDropTable
	StmtDropIndex
	StmtDropColumn
	StmtNonDDL // Statements that do not change the reconstructed table state.
)

// Classifier classifies SQL statements by type
type Classifier struct{}

// NewClassifier creates a new statement classifier
func NewClassifier() *Classifier {
	return &Classifier{}
}

// Classify determines the kind of SQL statement
// Uses fast case-insensitive prefix matching to skip non-DDL statements
func (c *Classifier) Classify(stmt string) StatementKind {
	// Trim whitespace and normalize
	stmt = strings.TrimSpace(stmt)
	if stmt == "" {
		return StmtUnknown
	}

	// Convert to uppercase for comparison
	upper := strings.ToUpper(stmt)

	// Fast prefix matching for DDL statements
	switch {
	case strings.HasPrefix(upper, "CREATE TABLE"):
		return StmtCreateTable
	case dropColumnStatement.MatchString(stmt):
		// Checked before other ALTER TABLE statements, which do not parse
		// DROP COLUMN, so a dropped column is read back into schema state.
		return StmtDropColumn
	case strings.HasPrefix(upper, "ALTER TABLE"):
		return StmtAlterTable
	case strings.HasPrefix(upper, "DO ") && strings.Contains(upper, "ALTER TABLE"):
		// The PostgreSQL builder guards foreign keys with DO $$ ... ALTER TABLE ... $$.
		return StmtAlterTable
	case strings.HasPrefix(upper, "CREATE INDEX") || strings.HasPrefix(upper, "CREATE UNIQUE INDEX"):
		return StmtCreateIndex
	case strings.HasPrefix(upper, "DROP TABLE"):
		return StmtDropTable
	case strings.HasPrefix(upper, "DROP INDEX"):
		return StmtDropIndex
	case isTypeSetupStatement(stmt):
		// Custom types and extensions must precede tables that use them, but
		// they do not have a representation in the reconstructed table state.
		return StmtNonDDL
	}

	// Check for non-DDL statements (skip these)
	nonDDLPrefixes := []string{
		"SELECT", "INSERT", "UPDATE", "DELETE",
		"WITH", "EXPLAIN", "ANALYZE",
		"GRANT", "REVOKE", "COMMIT", "ROLLBACK",
		"SET ", "SHOW", "DESCRIBE", "DESC",
	}

	for _, prefix := range nonDDLPrefixes {
		if strings.HasPrefix(upper, prefix) {
			return StmtNonDDL
		}
	}

	// Unknown statement - might be DDL we don't recognize yet
	return StmtUnknown
}

// IsDDL returns true if the statement kind is a DDL statement
func (k StatementKind) IsDDL() bool {
	switch k {
	case StmtCreateTable, StmtAlterTable, StmtCreateIndex,
		StmtDropTable, StmtDropIndex, StmtDropColumn:
		return true
	default:
		return false
	}
}

// String returns a string representation of the statement kind
func (k StatementKind) String() string {
	switch k {
	case StmtCreateTable:
		return "CREATE TABLE"
	case StmtAlterTable:
		return "ALTER TABLE"
	case StmtCreateIndex:
		return "CREATE INDEX"
	case StmtDropTable:
		return "DROP TABLE"
	case StmtDropIndex:
		return "DROP INDEX"
	case StmtDropColumn:
		return "DROP COLUMN"
	case StmtNonDDL:
		return "NON-DDL"
	default:
		return "UNKNOWN"
	}
}

// typeSetupObjects are the objects whose DDL defines types rather than
// tables: custom types, domains and the extensions that provide types.
var typeSetupObjects = []string{"TYPE", "DOMAIN", "EXTENSION"}

// isTypeSetupStatement reports whether stmt creates, alters, drops or
// comments on a type, domain or extension. It reads tokens, so any
// whitespace or comment may separate the keywords.
func isTypeSetupStatement(stmt string) bool {
	var words []sqlToken
	for pos := 0; len(words) < 4; {
		token, next, ok := nextSQLToken(stmt, pos)
		if !ok || next == pos {
			break
		}
		words = append(words, token)
		pos = next
	}
	if len(words) < 2 {
		return false
	}
	var object sqlToken
	switch {
	case words[0].isWord("CREATE") && len(words) >= 4 && words[1].isWord("OR") && words[2].isWord("REPLACE"):
		object = words[3]
	case words[0].isWord("CREATE"), words[0].isWord("ALTER"), words[0].isWord("DROP"):
		object = words[1]
	case words[0].isWord("COMMENT") && len(words) >= 3 && words[1].isWord("ON"):
		object = words[2]
	default:
		return false
	}
	for _, name := range typeSetupObjects {
		if object.isWord(name) {
			return true
		}
	}
	return false
}
