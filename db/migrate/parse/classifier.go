package parse

import (
	"regexp"
	"slices"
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
	StmtComment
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
	case isTableOrColumnCommentStatement(stmt):
		return StmtComment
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
		StmtDropTable, StmtDropIndex, StmtDropColumn, StmtComment:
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
	case StmtComment:
		return "COMMENT"
	case StmtNonDDL:
		return "NON-DDL"
	default:
		return "UNKNOWN"
	}
}

// typeSetupObjects are the objects whose DDL defines types rather than
// tables: custom types, domains and the extensions that provide types.
var typeSetupObjects = []string{"TYPE", "DOMAIN", "EXTENSION"}

// isTableOrColumnCommentStatement reports whether stmt is a PostgreSQL
// COMMENT ON TABLE or COMMENT ON COLUMN statement.
func isTableOrColumnCommentStatement(stmt string) bool {
	words := leadingSQLTokens(stmt, 3)
	if !startsWithWords(words, "COMMENT", "ON") || len(words) < 3 {
		return false
	}
	return words[2].isWord("TABLE") || words[2].isWord("COLUMN")
}

// isTypeSetupStatement reports whether stmt creates, alters, drops or
// comments on a type, domain or extension. It reads tokens, so any
// whitespace or comment may separate the keywords.
func isTypeSetupStatement(stmt string) bool {
	words := leadingSQLTokens(stmt, 4)
	var objectAt int
	switch {
	case startsWithWords(words, "CREATE", "OR", "REPLACE"):
		objectAt = 3
	case startsWithWords(words, "CREATE"), startsWithWords(words, "ALTER"), startsWithWords(words, "DROP"):
		objectAt = 1
	case startsWithWords(words, "COMMENT", "ON"):
		objectAt = 2
	default:
		return false
	}
	if objectAt >= len(words) {
		return false
	}
	object := words[objectAt]
	return slices.ContainsFunc(typeSetupObjects, object.isWord)
}

// leadingSQLTokens returns up to limit tokens from the start of stmt.
func leadingSQLTokens(stmt string, limit int) []sqlToken {
	var tokens []sqlToken
	for pos := 0; len(tokens) < limit; {
		token, next, ok := nextSQLToken(stmt, pos)
		if !ok || next == pos {
			break
		}
		tokens = append(tokens, token)
		pos = next
	}
	return tokens
}

// startsWithWords reports whether tokens begin with the given keywords.
func startsWithWords(tokens []sqlToken, words ...string) bool {
	if len(tokens) < len(words) {
		return false
	}
	for i, word := range words {
		if !tokens[i].isWord(word) {
			return false
		}
	}
	return true
}
