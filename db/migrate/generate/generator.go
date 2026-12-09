package generate

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/sql"
	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
	"github.com/gosaz-dev/gosaz/db/migrate/state"
)

// MigrationGenerator generates migrations from model definitions
type MigrationGenerator struct {
	modelsDir     string
	migrationsDir string
	driver        core.Driver
	detector      ChangeDetector
	sqlBuilder    sql.SQLBuilder
	stateManager  state.StateManager
}

// NewMigrationGenerator creates a new migration generator with dependency injection
// This maintains backward compatibility with the original 5-argument signature
func NewMigrationGenerator(
	modelsDir, migrationsDir string,
	detector ChangeDetector,
	sqlBuilder sql.SQLBuilder,
	stateManager state.StateManager,
) (*MigrationGenerator, error) {
	// Default driver from config
	driver := core.Driver(config.NewConfig().GetDriver())
	return NewMigrationGeneratorWithDriver(modelsDir, migrationsDir, driver, detector, sqlBuilder, stateManager)
}

// NewMigrationGeneratorWithDriver creates a new migration generator with explicit driver
func NewMigrationGeneratorWithDriver(
	modelsDir, migrationsDir string,
	driver core.Driver,
	detector ChangeDetector,
	sqlBuilder sql.SQLBuilder,
	stateManager state.StateManager,
) (*MigrationGenerator, error) {
	return &MigrationGenerator{
		modelsDir:     modelsDir,
		migrationsDir: migrationsDir,
		driver:        driver,
		detector:      detector,
		sqlBuilder:    sqlBuilder,
		stateManager:  stateManager,
	}, nil
}

// NewMigrationGeneratorWithDefaults creates a new migration generator with default dependencies
func NewMigrationGeneratorWithDefaults(modelsDir, migrationsDir string) (*MigrationGenerator, error) {
	driver := core.Driver(config.NewConfig().GetDriver())
	return NewMigrationGeneratorWithDriver(modelsDir, migrationsDir, driver, nil, nil, nil)
}

// NewMigrationGeneratorForDriver creates a new migration generator with default dependencies for the given driver
func NewMigrationGeneratorForDriver(modelsDir, migrationsDir string, driver core.Driver) (*MigrationGenerator, error) {
	return NewMigrationGeneratorForDriverWithOptions(modelsDir, migrationsDir, driver, state.LoaderOptions{})
}

// NewMigrationGeneratorForDriverWithOptions creates a migration generator for the given driver and state loader options.
func NewMigrationGeneratorForDriverWithOptions(
	modelsDir, migrationsDir string,
	driver core.Driver,
	loaderOpts state.LoaderOptions,
) (*MigrationGenerator, error) {
	detector := NewDetectorForDriver(driver)
	sqlBuilder, err := sql.NewSQLBuilder(driver)
	if err != nil {
		return nil, fmt.Errorf("failed to create SQL builder: %w", err)
	}
	stateManager := state.NewFileStateLoaderWithOptions(migrationsDir, loaderOpts)
	return NewMigrationGeneratorWithDriver(modelsDir, migrationsDir, driver, detector, sqlBuilder, stateManager)
}

// GenerateOptions configures the generated migration.
type GenerateOptions struct {
	WithDown bool
	Renames  []string
	NoRename bool
}

// MigrationPlan holds the result of planning a migration without writing files.
type MigrationPlan struct {
	NoModels    bool
	Changes     []core.Change
	UpSQL       string
	DownSQL     string
	TxMode      sqlfile.TxMode
	Diagnostics []*state.ParseErrorInfo
}

// HasChanges reports whether the plan contains executable schema changes.
func (p *MigrationPlan) HasChanges() bool {
	return p != nil && len(p.Changes) > 0 && strings.TrimSpace(p.UpSQL) != ""
}

// Plan computes the migration changes, SQL, transaction mode, and state-loader
// diagnostics for the configured models and migrations directories without writing files.
func (g *MigrationGenerator) Plan(opts GenerateOptions) (*MigrationPlan, error) {
	parser := codegen.NewASTParser()
	currentDefs, err := parser.ParseDirectory(g.modelsDir)
	if err != nil {
		return nil, core.NewMigrationError(
			core.ErrParseFailed,
			"failed to parse models",
			err,
		)
	}

	// A partial AST model must never become an authoritative schema diff.
	// Unsupported table/field expressions could otherwise generate DROP SQL.
	if diagnostics := parser.Diagnostics(); len(diagnostics) > 0 {
		return nil, core.NewMigrationError(core.ErrParseFailed,
			fmt.Sprintf("cannot safely generate migrations from unsupported model expressions: %s", diagnostics[0]), nil)
	}

	if len(currentDefs) == 0 {
		return &MigrationPlan{NoModels: true}, nil
	}

	if err := checkDuplicateTableNames(currentDefs); err != nil {
		return nil, err
	}

	schemaState, err := g.stateManager.Load()
	var diagnostics []*state.ParseErrorInfo
	if fileLoader, ok := g.stateManager.(*state.FileStateLoader); ok {
		diagnostics = fileLoader.GetParseErrors()
	}
	if err != nil {
		return &MigrationPlan{Diagnostics: diagnostics}, core.NewMigrationError(
			core.ErrStateMismatch,
			"failed to load state",
			err,
		)
	}

	if schemaState == nil {
		schemaState = &state.SchemaState{
			Tables: make(map[string]*state.TableState),
		}
	}

	previousDefs := schemaState.ToModelDefinitions()

	changes, err := g.detectChanges(currentDefs, previousDefs, opts)
	if err != nil {
		return &MigrationPlan{Diagnostics: diagnostics}, core.NewMigrationError(
			core.ErrInvalidChange,
			"failed to detect changes",
			err,
		)
	}

	currentDefs, changes, err = g.preserveOutOfScopeTables(currentDefs, previousDefs, changes, opts)
	if err != nil {
		return &MigrationPlan{Diagnostics: diagnostics}, err
	}

	if len(changes) == 0 {
		return &MigrationPlan{Diagnostics: diagnostics}, nil
	}

	if err := validateChanges(changes, currentDefs); err != nil {
		return &MigrationPlan{Diagnostics: diagnostics}, core.NewMigrationError(
			core.ErrValidationFailed,
			"validation failed",
			err,
		)
	}

	upSQL, err := g.sqlBuilder.BuildUpSQL(changes)
	if err != nil {
		return &MigrationPlan{Diagnostics: diagnostics}, core.NewMigrationError(
			core.ErrInvalidChange,
			"failed to generate up SQL",
			err,
		)
	}

	if strings.TrimSpace(upSQL) == "" {
		return &MigrationPlan{Diagnostics: diagnostics}, nil
	}

	var downSQL string
	if opts.WithDown {
		downSQL, err = g.sqlBuilder.BuildDownSQL(changes)
		if err != nil {
			return &MigrationPlan{Diagnostics: diagnostics}, core.NewMigrationError(
				core.ErrInvalidChange,
				"failed to generate down SQL",
				err,
			)
		}
	}

	txMode, err := migrationTxMode(upSQL, downSQL)
	if err != nil {
		return &MigrationPlan{Diagnostics: diagnostics}, core.NewMigrationError(
			core.ErrInvalidChange,
			"failed to inspect generated SQL",
			err,
		)
	}

	return &MigrationPlan{
		Changes:     changes,
		UpSQL:       upSQL,
		DownSQL:     downSQL,
		TxMode:      txMode,
		Diagnostics: diagnostics,
	}, nil
}

// detectChanges runs the configured detector with options when supported,
// keeping custom ChangeDetector implementations source-compatible.
func (g *MigrationGenerator) detectChanges(
	currentDefs, previousDefs []*codegen.ModelDefinition,
	opts GenerateOptions,
) ([]core.Change, error) {
	if detector, ok := g.detector.(interface {
		DetectChangesWithOptions([]*codegen.ModelDefinition, []*codegen.ModelDefinition, GenerateOptions) ([]core.Change, error)
	}); ok {
		return detector.DetectChangesWithOptions(currentDefs, previousDefs, opts)
	}
	return g.detector.DetectChanges(currentDefs, previousDefs)
}

// preserveOutOfScopeTables prevents dropping tables whose models still exist
// elsewhere in the project when makemigrations scans a subset directory.
func (g *MigrationGenerator) preserveOutOfScopeTables(
	currentDefs, previousDefs []*codegen.ModelDefinition,
	changes []core.Change,
	opts GenerateOptions,
) ([]*codegen.ModelDefinition, []core.Change, error) {
	var droppedTables []string
	for _, ch := range changes {
		if dt, ok := ch.(*core.DropTable); ok {
			droppedTables = append(droppedTables, dt.Table)
		}
	}
	if len(droppedTables) == 0 {
		return currentDefs, changes, nil
	}

	absModelsDir, err := filepath.Abs(g.modelsDir)
	if err != nil {
		return nil, nil, core.NewMigrationError(
			core.ErrParseFailed,
			fmt.Sprintf("cannot drop table(s) %s: could not resolve models directory %s", strings.Join(droppedTables, ", "), g.modelsDir),
			err,
		)
	}
	projectRoot, found := findProjectRoot(absModelsDir)
	if !found || projectRoot == absModelsDir {
		return currentDefs, changes, nil
	}

	projectParser := codegen.NewASTParser()
	projectDefs, err := projectParser.ParseDirectory(projectRoot)
	if err != nil {
		return nil, nil, core.NewMigrationError(
			core.ErrParseFailed,
			fmt.Sprintf("cannot drop table(s) %s: project root %s could not be scanned to confirm model deletion", strings.Join(droppedTables, ", "), projectRoot),
			err,
		)
	}
	if diags := projectParser.Diagnostics(); len(diags) > 0 {
		return nil, nil, core.NewMigrationError(
			core.ErrParseFailed,
			fmt.Sprintf("cannot drop table(s) %s: project root %s could not be scanned to confirm model deletion: %s", strings.Join(droppedTables, ", "), projectRoot, diags[0]),
			nil,
		)
	}

	projectTables := make(map[string]bool, len(projectDefs))
	for _, def := range expandManyToManyTables(projectDefs) {
		projectTables[getTableName(def)] = true
	}

	prevByTable := make(map[string]*codegen.ModelDefinition, len(previousDefs))
	for _, def := range previousDefs {
		prevByTable[getTableName(def)] = def
	}

	preserved := false
	for _, tableName := range droppedTables {
		if !projectTables[tableName] {
			continue
		}
		if prevDef, ok := prevByTable[tableName]; ok {
			currentDefs = append(currentDefs, prevDef)
			preserved = true
		}
	}
	if !preserved {
		return currentDefs, changes, nil
	}

	recomputed, err := g.detectChanges(currentDefs, previousDefs, opts)
	if err != nil {
		return nil, nil, core.NewMigrationError(
			core.ErrInvalidChange,
			"failed to detect changes",
			err,
		)
	}
	return currentDefs, recomputed, nil
}

// findProjectRoot walks up from dir to the nearest ancestor containing go.mod.
func findProjectRoot(dir string) (string, bool) {
	cur := dir
	for {
		if info, err := os.Stat(filepath.Join(cur, "go.mod")); err == nil && !info.IsDir() {
			return cur, true
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", false
		}
		cur = parent
	}
}

// checkDuplicateTableNames returns a validation error when two model
// definitions resolve to the same database table name.
func checkDuplicateTableNames(defs []*codegen.ModelDefinition) error {
	seen := make(map[string]*codegen.ModelDefinition, len(defs))
	for _, def := range defs {
		tableName := getTableName(def)
		if prev, exists := seen[tableName]; exists {
			return core.NewMigrationError(
				core.ErrValidationFailed,
				fmt.Sprintf("models %s.%s and %s.%s both map to table %q", prev.Package, prev.Name, def.Package, def.Name, tableName),
				nil,
			)
		}
		seen[tableName] = def
	}
	return nil
}

// GenerateMigrations generates a forward-only migration from model definitions.
func (g *MigrationGenerator) GenerateMigrations(name string) error {
	return g.GenerateMigrationsWithOptions(name, GenerateOptions{})
}

// GenerateMigrationsWithOptions generates a migration from model definitions.
func (g *MigrationGenerator) GenerateMigrationsWithOptions(name string, opts GenerateOptions) error {
	if name == "" || strings.ContainsAny(name, "/\\<>:\"|?*\x00") || strings.HasSuffix(name, ".up") || strings.HasSuffix(name, ".down") {
		return fmt.Errorf("invalid migration name %q", name)
	}

	plan, err := g.Plan(opts)
	if err != nil {
		return err
	}
	if plan.NoModels {
		return core.NewMigrationError(
			core.ErrInvalidChange,
			fmt.Sprintf("no model definitions found in %s", g.modelsDir),
			nil,
		)
	}
	if !plan.HasChanges() {
		return nil
	}

	downSQL := plan.DownSQL
	if opts.WithDown && strings.TrimSpace(downSQL) == "" {
		downSQL = "-- Add rollback SQL here to make this migration reversible."
	}

	// Get next version
	version, err := getNextVersion(g.migrationsDir)
	if err != nil {
		return core.NewMigrationError(
			core.ErrInvalidChange,
			"failed to get next version",
			err,
		)
	}

	path := filepath.Join(g.migrationsDir, fmt.Sprintf("%s_%s.sql", version, name))
	if err := os.MkdirAll(g.migrationsDir, 0750); err != nil {
		return core.NewMigrationError(core.ErrInvalidChange, "failed to create migrations directory", err)
	}
	content := sqlfile.RenderFile(plan.UpSQL+"\n", downSQL, plan.TxMode)
	if err := writeMigrationFile(path, []byte(content)); err != nil {
		return core.NewMigrationError(core.ErrInvalidChange, "failed to write migration file", err)
	}

	// Update state
	if err := g.stateManager.Apply(plan.Changes); err != nil {
		return core.NewMigrationError(
			core.ErrStateMismatch,
			"failed to update state",
			err,
		)
	}

	return nil
}

// validateChanges validates that all changes are valid before SQL generation
func validateChanges(changes []core.Change, defs []*codegen.ModelDefinition) error {
	defs = expandManyToManyTables(defs)
	// Build a map of table names to their definitions for quick lookup
	tableDefs := make(map[string]*codegen.ModelDefinition)
	for _, def := range defs {
		tableName := getTableNameFromDef(def)
		tableDefs[tableName] = def
	}

	for _, change := range changes {
		switch c := change.(type) {
		case *core.AddForeignKey:
			// Validate target table exists
			if c.TargetTable == "" {
				return fmt.Errorf("foreign key %s.%s has empty target table", c.Table, c.Relation.Name)
			}
			// Validate source table exists
			if _, exists := tableDefs[c.Table]; !exists {
				return fmt.Errorf("foreign key references non-existent table: %s", c.Table)
			}
			_, targetExists := tableDefs[c.TargetTable]
			if !targetExists && !isIdentityTable(c.TargetTable) {
				return fmt.Errorf("foreign key %s.%s references non-existent target table: %s", c.Table, c.Relation.Name, c.TargetTable)
			}
		}
	}
	return nil
}

func isIdentityTable(table string) bool {
	for _, identityTable := range identityModelTables {
		if table == identityTable {
			return true
		}
	}
	return false
}

func migrationTxMode(upSQL, _ string) (sqlfile.TxMode, error) {
	statements, err := sqlfile.SplitStatements(upSQL)
	if err != nil {
		return "", err
	}
	if _, found := sqlfile.ContainsNonTxDDL(statements); found {
		return sqlfile.TxModeNone, nil
	}
	return sqlfile.TxModeFile, nil
}

func readCatalog(dir string) ([]sqlfile.ParsedFile, error) {
	root, err := os.OpenRoot(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return sqlfile.ParseCatalog(root.FS(), ".")
}

func getNextVersion(migrationsDir string) (string, error) {
	if _, err := readCatalog(migrationsDir); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(migrationsDir)
	if errors.Is(err, os.ErrNotExist) {
		return "000001", nil
	}
	if err != nil {
		return "", err
	}
	defer root.Close()
	next, err := sqlfile.NextVersion(root.FS(), ".")
	if err != nil {
		return "", err
	}
	if next > math.MaxInt64 {
		return "", fmt.Errorf("migration version overflow")
	}
	return fmt.Sprintf("%06d", next), nil
}

// getTableNameFromDef gets the table name from a model definition (helper)
func getTableNameFromDef(def *codegen.ModelDefinition) string {
	if def.Meta.TableName != "" {
		return def.Meta.TableName
	}
	return fmt.Sprintf("%ss", toSnakeCaseFromDef(def.Name))
}

// toSnakeCaseFromDef converts CamelCase to snake_case (helper)
func toSnakeCaseFromDef(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return string(result)
}
