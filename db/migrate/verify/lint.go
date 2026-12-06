package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gosaz-dev/gosaz/db/migrate/parse"
	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
)

// Linter lints migration files for common issues
type Linter struct {
	rules []LintRule
}

// NewLinter creates a new migration linter
func NewLinter() *Linter {
	return &Linter{
		rules: getDefaultRules(),
	}
}

// LintResult represents a linting result
type LintResult struct {
	File    string
	Level   string // "error", "warning", "info"
	Message string
	Line    int
}

// LintMigration lints a migration file
func (l *Linter) LintMigration(filePath string) ([]LintResult, error) {
	content, err := os.ReadFile(filepath.Clean(filePath))
	if err != nil {
		return nil, fmt.Errorf("failed to read migration file: %w", err)
	}

	file, err := sqlfile.ParseFile(filepath.Base(filePath), string(content))
	if err != nil {
		return nil, err
	}
	return l.lintFile(filePath, file)
}

func (l *Linter) lintFile(path string, file sqlfile.ParsedFile) ([]LintResult, error) {
	var results []LintResult
	for _, direction := range []struct{ name, sql string }{{"up", file.UpSQL}, {"down", file.DownSQL}} {
		statements, err := sqlfile.SplitStatements(direction.sql)
		if err != nil {
			return nil, fmt.Errorf("%s (%s): %w", path, direction.name, err)
		}
		if _, found := sqlfile.ContainsTxControl(statements); found {
			results = append(results, LintResult{File: path, Level: "error", Message: direction.name + " SQL contains explicit transaction control (managed by runner)"})
		}
		if file.TxMode == sqlfile.TxModeFile {
			if _, found := sqlfile.ContainsNonTxDDL(statements); found {
				results = append(results, LintResult{File: path, Level: "error", Message: direction.name + " SQL requires -- gosaz:txmode none"})
			}
		}
	}

	lines := strings.Split(file.UpSQL, "\n")
	downLines := strings.Split(file.DownSQL, "\n")
	for _, rule := range l.rules {
		results = append(results, rule.Check(path, file.UpSQL, lines)...)
		if _, ok := rule.(downSQLRule); ok && strings.TrimSpace(file.DownSQL) != "" {
			for _, result := range rule.Check(path, file.DownSQL, downLines) {
				result.Message = "down SQL: " + result.Message
				results = append(results, result)
			}
		}
	}
	return results, nil
}

// downSQLRule marks a rule that also applies to down SQL. Most rules flag
// what a rollback legitimately does, such as dropping what up created.
type downSQLRule interface {
	LintRule
	checksDownSQL()
}

// LintMigrationsDir lints the single-file catalog in a directory.
func (l *Linter) LintMigrationsDir(migrationsDir string) ([]LintResult, error) {
	root, err := os.OpenRoot(migrationsDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files, err := sqlfile.ParseCatalog(root.FS(), ".")
	if err != nil {
		return nil, err
	}
	var allResults []LintResult
	for _, file := range files {
		results, err := l.lintFile(filepath.Join(migrationsDir, file.Filename), file)
		if err != nil {
			return nil, err
		}
		allResults = append(allResults, results...)
	}
	return allResults, nil
}

// LintRule defines a linting rule
type LintRule interface {
	Check(filePath, content string, lines []string) []LintResult
	Name() string
}

// getDefaultRules returns default linting rules
func getDefaultRules() []LintRule {
	return []LintRule{
		&LargeMigrationRule{},
		&HardcodedValuesRule{},
		&MissingCommentsRule{},
		&InconsistentNamingRule{},
		&DestructiveOperationRule{},
		&DataLossWarningRule{},
		&CustomTypeUsingRule{},
		&PerformanceImpactRule{},
	}
}

// CustomTypeUsingRule requires an explicit conversion expression when a
// handwritten migration changes a column to a custom PostgreSQL type.
type CustomTypeUsingRule struct{}

func (r *CustomTypeUsingRule) Name() string {
	return "custom-type-using"
}

// checksDownSQL: a rollback that changes a column back to a custom type
// needs a cast as much as the forward migration does.
func (r *CustomTypeUsingRule) checksDownSQL() {}

func (r *CustomTypeUsingRule) Check(filePath, content string, lines []string) []LintResult {
	statements, err := sqlfile.SplitStatements(content)
	if err != nil {
		return nil
	}
	var results []LintResult
	for _, statement := range statements {
		for _, change := range parse.AlterColumnTypeChanges(statement) {
			if change.HasUsing || parse.IsBuiltInSQLType(change.Type) {
				continue
			}
			results = append(results, LintResult{
				File:    filePath,
				Level:   "error",
				Message: fmt.Sprintf("custom column type change of %s.%s to %s needs an explicit USING cast", change.Table, change.Column, parse.CanonicalSQLType(change.Type)),
			})
		}
	}
	return results
}

// LargeMigrationRule checks for migrations that are too large
type LargeMigrationRule struct{}

func (r *LargeMigrationRule) Name() string {
	return "large-migration"
}

func (r *LargeMigrationRule) Check(filePath, content string, lines []string) []LintResult {
	var results []LintResult
	const maxLines = 500
	if len(lines) > maxLines {
		results = append(results, LintResult{
			File:    filePath,
			Level:   "warning",
			Message: fmt.Sprintf("Migration is very large (%d lines), consider splitting", len(lines)),
			Line:    0,
		})
	}
	return results
}

// HardcodedValuesRule checks for hardcoded values that should be parameterized
type HardcodedValuesRule struct{}

func (r *HardcodedValuesRule) Name() string {
	return "hardcoded-values"
}

func (r *HardcodedValuesRule) Check(filePath, content string, lines []string) []LintResult {
	var results []LintResult
	// Check for hardcoded IDs (common anti-pattern)
	hardcodedIDPattern := regexp.MustCompile(`\b(id|ID)\s*=\s*\d+`)
	if hardcodedIDPattern.MatchString(content) {
		results = append(results, LintResult{
			File:    filePath,
			Level:   "info",
			Message: "Migration contains hardcoded ID values",
			Line:    0,
		})
	}
	return results
}

// MissingCommentsRule checks for migrations without comments
type MissingCommentsRule struct{}

func (r *MissingCommentsRule) Name() string {
	return "missing-comments"
}

func (r *MissingCommentsRule) Check(filePath, content string, lines []string) []LintResult {
	var results []LintResult
	if !strings.Contains(content, "--") && !strings.Contains(content, "/*") {
		results = append(results, LintResult{
			File:    filePath,
			Level:   "info",
			Message: "Migration has no comments explaining its purpose",
			Line:    0,
		})
	}
	return results
}

// InconsistentNamingRule checks for inconsistent naming conventions
type InconsistentNamingRule struct{}

func (r *InconsistentNamingRule) Name() string {
	return "inconsistent-naming"
}

func (r *InconsistentNamingRule) Check(filePath, content string, lines []string) []LintResult {
	var results []LintResult
	// Check for mixed case table names
	mixedCasePattern := regexp.MustCompile(`CREATE TABLE\s+([A-Z][a-z]+[A-Z])`)
	if mixedCasePattern.MatchString(content) {
		results = append(results, LintResult{
			File:    filePath,
			Level:   "warning",
			Message: "Migration uses mixed case table names (should use snake_case)",
			Line:    0,
		})
	}
	return results
}

// DestructiveOperationRule checks for destructive operations that could cause data loss
type DestructiveOperationRule struct{}

func (r *DestructiveOperationRule) Name() string {
	return "destructive-operation"
}

func (r *DestructiveOperationRule) Check(filePath, content string, lines []string) []LintResult {
	var results []LintResult
	for _, finding := range destructiveFindings(content) {
		results = append(results, LintResult{File: filePath, Level: finding.level, Message: finding.message})
	}

	return results
}

// DataLossWarningRule checks for operations that could cause data loss
type DataLossWarningRule struct{}

func (r *DataLossWarningRule) Name() string {
	return "data-loss-warning"
}

func (r *DataLossWarningRule) Check(filePath, content string, lines []string) []LintResult {
	var results []LintResult
	for _, message := range columnDataLossWarnings(content) {
		results = append(results, LintResult{File: filePath, Level: "warning", Message: message})
	}
	return results
}

// PerformanceImpactRule checks for operations that could impact performance
type PerformanceImpactRule struct{}

func (r *PerformanceImpactRule) Name() string {
	return "performance-impact"
}

func (r *PerformanceImpactRule) Check(filePath, content string, lines []string) []LintResult {
	var results []LintResult
	upperContent := strings.ToUpper(content)

	// Check for CREATE INDEX (could lock table)
	if strings.Contains(upperContent, "CREATE INDEX") && !strings.Contains(upperContent, "CONCURRENTLY") {
		results = append(results, LintResult{
			File:    filePath,
			Level:   "info",
			Message: "INFO: CREATE INDEX without CONCURRENTLY - will lock table during creation (PostgreSQL)",
			Line:    0,
		})
	}

	// Check for ALTER TABLE ADD COLUMN with default (could rewrite table in PostgreSQL)
	if strings.Contains(upperContent, "ALTER TABLE") && strings.Contains(upperContent, "ADD COLUMN") && strings.Contains(upperContent, "DEFAULT") {
		results = append(results, LintResult{
			File:    filePath,
			Level:   "info",
			Message: "INFO: Adding column with default value may rewrite table (PostgreSQL) - consider adding as NULL first",
			Line:    0,
		})
	}

	// Check for large UPDATE statements
	updatePattern := regexp.MustCompile(`(?i)UPDATE\s+\w+\s+SET`)
	updateCount := len(updatePattern.FindAllString(content, -1))
	if updateCount > 5 {
		results = append(results, LintResult{
			File:    filePath,
			Level:   "info",
			Message: fmt.Sprintf("INFO: Multiple UPDATE statements (%d) - consider batching for large tables", updateCount),
			Line:    0,
		})
	}

	return results
}
