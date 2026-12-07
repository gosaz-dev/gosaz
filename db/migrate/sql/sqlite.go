package sql

import (
	"fmt"
	"maps"
	"strings"

	"github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/dialect"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
)

// SQLiteBuilder implements SQLBuilder for SQLite
type SQLiteBuilder struct {
	*baseBuilder
}

// NewSQLiteBuilder creates a new SQLite SQL builder
func NewSQLiteBuilder() SQLBuilder {
	return &SQLiteBuilder{
		baseBuilder: &baseBuilder{
			isSQLite:   true,
			isPostgres: false,
		},
	}
}

func collectTableForeignKeys(changes []core.Change) (map[string]bool, map[string][]*core.AddForeignKey) {
	createdTables := make(map[string]bool)
	for _, change := range changes {
		if ct, ok := change.(*core.CreateTable); ok {
			createdTables[ct.TableName()] = true
		}
	}

	tableFKs := make(map[string][]*core.AddForeignKey)
	for _, change := range changes {
		if fk, ok := change.(*core.AddForeignKey); ok && createdTables[fk.Table] {
			tableFKs[fk.Table] = append(tableFKs[fk.Table], fk)
		}
	}

	return createdTables, tableFKs
}

// collectTableConstraints groups the constraints added to tables created in
// the same migration, which SQLite declares inside CREATE TABLE because it has
// no ALTER TABLE .. ADD CONSTRAINT.
func collectTableConstraints(changes []core.Change, createdTables map[string]bool) map[string][]*core.AddConstraint {
	tableConstraints := make(map[string][]*core.AddConstraint)
	for _, change := range changes {
		if c, ok := change.(*core.AddConstraint); ok && createdTables[c.Table] {
			tableConstraints[c.Table] = append(tableConstraints[c.Table], c)
		}
	}
	return tableConstraints
}

func unsupportedSQLiteError(operation string) *core.MigrationError {
	return core.NewMigrationError(
		core.ErrInvalidChange,
		fmt.Sprintf("%s is not supported on SQLite without rebuilding the table", operation),
		nil,
	)
}

// BuildUpSQL generates the up migration SQL for a list of changes
func (b *SQLiteBuilder) BuildUpSQL(changes []core.Change) (string, error) {
	createdTables, tableFKs := collectTableForeignKeys(changes)
	tableConstraints := collectTableConstraints(changes, createdTables)
	orderedChanges := orderChanges(changes)
	var statements []string

	for _, change := range orderedChanges {
		var sql string
		var err error

		switch c := change.(type) {
		case *core.CreateTable:
			sql, err = b.buildCreateTable(c, tableFKs[c.TableName()], tableConstraints[c.TableName()])
		case *core.AddForeignKey:
			if createdTables[c.Table] {
				continue
			}
			sql, err = b.buildChangeUpSQL(change)
		case *core.AddConstraint:
			if createdTables[c.Table] {
				continue
			}
			sql, err = b.buildChangeUpSQL(change)
		default:
			sql, err = b.buildChangeUpSQL(change)
		}

		if err != nil {
			return "", core.NewMigrationError(
				core.ErrInvalidChange,
				fmt.Sprintf("failed to generate SQL for %s", change.Type()),
				err,
			)
		}
		if sql != "" {
			statements = append(statements, sql)
		}
	}

	return strings.Join(statements, "\n\n"), nil
}

// BuildDownSQL generates the down migration SQL for a list of changes
func (b *SQLiteBuilder) BuildDownSQL(changes []core.Change) (string, error) {
	createdTables := make(map[string]bool)
	for _, change := range changes {
		if ct, ok := change.(*core.CreateTable); ok {
			createdTables[ct.TableName()] = true
		}
	}

	var statements []string
	orderedChanges := orderChanges(changes)

	for i := len(orderedChanges) - 1; i >= 0; i-- {
		change := orderedChanges[i]
		if fk, ok := change.(*core.AddForeignKey); ok && createdTables[fk.Table] {
			continue
		}
		if c, ok := change.(*core.AddConstraint); ok && createdTables[c.Table] {
			continue
		}

		sql, err := b.buildChangeDownSQL(change)
		if err != nil {
			return "", core.NewMigrationError(
				core.ErrInvalidChange,
				fmt.Sprintf("failed to generate down SQL for %s", change.Type()),
				err,
			)
		}
		if sql != "" {
			statements = append(statements, sql)
		}
	}

	return strings.Join(statements, "\n\n"), nil
}

// buildChangeUpSQL generates up SQL for a single change
func (b *SQLiteBuilder) buildChangeUpSQL(change core.Change) (string, error) {
	switch c := change.(type) {
	case *core.CreateTable:
		return b.BuildCreateTable(c)
	case *core.DropTable:
		return fmt.Sprintf("DROP TABLE IF EXISTS %s;", c.Table), nil
	case *core.RenameTable:
		return fmt.Sprintf("ALTER TABLE %s RENAME TO %s;", c.OldName, c.NewName), nil
	case *core.AddColumn:
		return b.BuildAddColumn(c)
	case *core.DropColumn:
		var index string
		if c.Column != nil {
			index, _ = c.Column.Options[core.SQLiteFieldUniqueIndexOption].(string)
		}
		return sqliteDropColumn(c.Table, c.ColumnName, index), nil
	case *core.ModifyColumn:
		return b.BuildModifyColumn(c)
	case *core.RenameColumn:
		return fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s;", c.Table, c.OldName, c.NewName), nil
	case *core.AddIndex:
		return b.BuildAddIndex(c)
	case *core.DropIndex:
		return fmt.Sprintf("DROP INDEX IF EXISTS %s;", c.IndexName), nil
	case *core.ModifyIndex:
		return b.BuildModifyIndex(c)
	case *core.AddForeignKey:
		return b.BuildAddForeignKey(c)
	case *core.DropForeignKey:
		return "", unsupportedSQLiteError("drop foreign key")
	case *core.ModifyForeignKey:
		return b.BuildModifyForeignKey(c)
	case *core.AddConstraint:
		return b.BuildAddConstraint(c)
	case *core.DropConstraint:
		return "", unsupportedSQLiteError("drop constraint")
	case *core.SetTableComment, *core.SetColumnComment:
		return "", nil
	case *core.RunSQL:
		// For RunSQL, return the SQL directly
		return c.SQL, nil
	case *core.RunGo:
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			"RunGo SQL comments are deprecated and unsupported; use 'saz makemigrations --go' for Go data migrations",
			nil,
		)
	default:
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			fmt.Sprintf("unknown change type: %T", change),
			nil,
		)
	}
}

// buildChangeDownSQL generates down SQL for a single change
func (b *SQLiteBuilder) buildChangeDownSQL(change core.Change) (string, error) {
	switch c := change.(type) {
	case *core.CreateTable:
		return fmt.Sprintf("DROP TABLE IF EXISTS %s;", c.TableName()), nil
	case *core.DropTable:
		if c.Definition != nil {
			// Foreign keys of a re-created table are not restored.
			return b.BuildCreateTable(&core.CreateTable{Table: c.Definition})
		}
		// Cannot generate down SQL for DropTable without original table definition
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			"cannot generate down SQL for DropTable without table definition",
			nil,
		)
	case *core.RenameTable:
		return fmt.Sprintf("ALTER TABLE %s RENAME TO %s;", c.NewName, c.OldName), nil
	case *core.AddColumn:
		var index string
		if optionBool(c.Column, "unique") {
			index = SQLiteFieldUniqueIndexName(c.Table, c.Column)
		}
		return sqliteDropColumn(c.Table, columnName(c.Column), index), nil
	case *core.DropColumn:
		if c.Column != nil {
			return b.BuildAddColumn(&core.AddColumn{Table: c.Table, Column: *c.Column})
		}
		// Cannot generate down SQL for DropColumn without original column definition
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			"cannot generate down SQL for DropColumn without column definition",
			nil,
		)
	case *core.ModifyColumn:
		// Reverse the modification
		return b.buildModifyColumnDown(c)
	case *core.RenameColumn:
		return fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s;", c.Table, c.NewName, c.OldName), nil
	case *core.AddIndex:
		indexName := c.Index.Name
		if indexName == "" {
			indexName = fmt.Sprintf("idx_%s_%s", c.Table, strings.Join(c.Index.Fields, "_"))
		}
		return fmt.Sprintf("DROP INDEX IF EXISTS %s;", indexName), nil
	case *core.DropIndex:
		if c.Index == nil {
			return "", core.NewMigrationError(
				core.ErrInvalidChange,
				"cannot generate down SQL for DropIndex without index definition",
				nil,
			)
		}
		return b.BuildAddIndex(&core.AddIndex{Table: c.Table, Index: *c.Index})
	case *core.ModifyIndex:
		// Reverse the modification
		reversed := &core.ModifyIndex{
			Table:    c.Table,
			OldIndex: c.NewIndex,
			NewIndex: c.OldIndex,
		}
		return b.BuildModifyIndex(reversed)
	case *core.AddForeignKey:
		return "", unsupportedSQLiteError("add foreign key")
	case *core.DropForeignKey:
		return "", unsupportedSQLiteError("drop foreign key")
	case *core.ModifyForeignKey:
		// Reverse the modification
		reversed := &core.ModifyForeignKey{
			Table:          c.Table,
			OldFK:          c.NewFK,
			NewFK:          c.OldFK,
			TargetTable:    c.PreviousTargetTable(),
			OldTargetTable: c.TargetTable,
		}
		return b.BuildModifyForeignKey(reversed)
	case *core.AddConstraint:
		return "", unsupportedSQLiteError("add constraint")
	case *core.DropConstraint:
		return "", unsupportedSQLiteError("drop constraint")
	case *core.SetTableComment, *core.SetColumnComment:
		return "", nil
	case *core.RunSQL:
		// For RunSQL, return the reverse SQL if provided
		if c.ReverseSQL != "" {
			return c.ReverseSQL, nil
		}
		if !c.CanReverse {
			return "-- This data migration is not reversible", nil
		}
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			"RunSQL migration is marked as reversible but no ReverseSQL provided",
			nil,
		)
	case *core.RunGo:
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			"RunGo SQL comments are deprecated and unsupported; use 'saz makemigrations --go' for Go data migrations",
			nil,
		)
	default:
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			fmt.Sprintf("unknown change type: %T", change),
			nil,
		)
	}
}

// BuildModifyColumn returns an error because SQLite has no ALTER COLUMN: a
// column changes only by rebuilding its table, which makemigrations does not
// generate (see "Changes makemigrations cannot generate" in the migrations
// guide). A comment-only migration would leave the change pending, so it
// would be proposed again on every run.
func (b *SQLiteBuilder) BuildModifyColumn(c *core.ModifyColumn) (string, error) {
	return "", unsupportedSQLiteError(fmt.Sprintf("modify column %s.%s", c.Table, c.NewColumn.Name))
}

// buildModifyColumnDown generates the reverse of ModifyColumn
func (b *SQLiteBuilder) buildModifyColumnDown(c *core.ModifyColumn) (string, error) {
	reversed := &core.ModifyColumn{
		Table:     c.Table,
		OldColumn: c.NewColumn,
		NewColumn: c.OldColumn,
	}
	return b.BuildModifyColumn(reversed)
}

// BuildCreateTable generates CREATE TABLE statement for SQLite
func (b *SQLiteBuilder) BuildCreateTable(c *core.CreateTable) (string, error) {
	return b.buildCreateTable(c, nil, nil)
}

// buildCreateTable generates CREATE TABLE statement with optional table-level
// foreign keys and constraints
func (b *SQLiteBuilder) buildCreateTable(c *core.CreateTable, fks []*core.AddForeignKey, constraints []*core.AddConstraint) (string, error) {
	tableName := c.TableName()
	var parts []string

	parts = append(parts, fmt.Sprintf("-- Create table: %s", tableName))
	parts = append(parts, fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (", tableName))

	var defs []string
	for _, field := range c.Table.Fields {
		colDef, err := b.BuildColumnDefinition(field)
		if err != nil {
			return "", fmt.Errorf("failed to build column %s: %w", field.Name, err)
		}
		defs = append(defs, "    "+colDef)
	}

	for _, fk := range fks {
		fkDef, err := formatForeignKeyConstraint(fk)
		if err != nil {
			return "", err
		}
		defs = append(defs, "    "+fkDef)
	}

	for _, constraint := range constraints {
		body, err := constraintBody(constraint.Constraint)
		if err != nil {
			return "", err
		}
		defs = append(defs, fmt.Sprintf("    CONSTRAINT %s %s", constraint.Constraint.Name, body))
	}

	parts = append(parts, strings.Join(defs, ",\n"))
	parts = append(parts, ");")

	return strings.Join(parts, "\n"), nil
}

// formatForeignKeyConstraint formats a foreign key constraint for table definition
func formatForeignKeyConstraint(c *core.AddForeignKey) (string, error) {
	if c.TargetTable == "" {
		return "", core.NewMigrationError(
			core.ErrInvalidChange,
			fmt.Sprintf("foreign key %s.%s has empty target table", c.Table, c.Relation.Name),
			nil,
		)
	}

	onDelete := "NO ACTION"
	if c.Relation.Options != nil {
		if onDeleteVal, ok := c.Relation.Options["on_delete"].(string); ok {
			onDelete = mapCascadeType(onDeleteVal)
		}
	}

	onUpdate := "NO ACTION"
	if c.Relation.Options != nil {
		if onUpdateVal, ok := c.Relation.Options["on_update"].(string); ok {
			onUpdate = mapCascadeType(onUpdateVal)
		}
	}

	return fmt.Sprintf("FOREIGN KEY (%s) REFERENCES %s (id) ON DELETE %s ON UPDATE %s",
		c.Relation.Name, c.TargetTable, onDelete, onUpdate), nil
}

// BuildAddColumn uses a unique index because SQLite rejects UNIQUE in ADD COLUMN.
func (b *SQLiteBuilder) BuildAddColumn(c *core.AddColumn) (string, error) {
	if !optionBool(c.Column, "unique") {
		return b.baseBuilder.BuildAddColumn(c)
	}
	column := c.Column
	column.Options = maps.Clone(column.Options)
	delete(column.Options, "unique")
	add, err := b.baseBuilder.BuildAddColumn(&core.AddColumn{Table: c.Table, Column: column})
	if err != nil {
		return "", err
	}
	d := dialect.NewSQLiteDialect()
	return fmt.Sprintf("%s\nCREATE UNIQUE INDEX %s ON %s (%s);",
		add, d.QuoteIdentifier(SQLiteFieldUniqueIndexName(c.Table, c.Column)), c.Table, d.QuoteIdentifier(columnName(column))), nil
}

// SQLiteFieldUniqueIndexName returns the index backing an added unique field.
func SQLiteFieldUniqueIndexName(table string, field generator.FieldDefinition) string {
	if name, ok := field.Options[core.SQLiteFieldUniqueIndexOption].(string); ok && name != "" {
		return name
	}
	// SQLite index names are database-wide. The table length disambiguates
	// table and column names that contain underscores.
	return fmt.Sprintf("%s%d_%s_%s", core.SQLiteFieldUniqueIndexPrefix, len(table), table, columnName(field))
}

func sqliteDropColumn(table, column, index string) string {
	if index != "" {
		d := dialect.NewSQLiteDialect()
		return fmt.Sprintf("DROP INDEX IF EXISTS %s;\nALTER TABLE %s DROP COLUMN %s;",
			d.QuoteIdentifier(index), table, d.QuoteIdentifier(column))
	}
	return fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s;", table, column)
}

// BuildAddIndex delegates to baseBuilder
func (b *SQLiteBuilder) BuildAddIndex(c *core.AddIndex) (string, error) {
	return b.baseBuilder.BuildAddIndex(c)
}

// BuildModifyIndex delegates to baseBuilder
func (b *SQLiteBuilder) BuildModifyIndex(c *core.ModifyIndex) (string, error) {
	return b.baseBuilder.BuildModifyIndex(c)
}

// BuildAddForeignKey returns an error because SQLite does not support ADD FOREIGN KEY via ALTER TABLE
func (b *SQLiteBuilder) BuildAddForeignKey(c *core.AddForeignKey) (string, error) {
	return "", unsupportedSQLiteError("add foreign key")
}

// BuildModifyForeignKey returns an error because SQLite cannot drop or add a
// foreign key of an existing table through ALTER TABLE.
func (b *SQLiteBuilder) BuildModifyForeignKey(c *core.ModifyForeignKey) (string, error) {
	return "", unsupportedSQLiteError("modify foreign key")
}

// BuildAddConstraint returns an error because SQLite has no ALTER TABLE ..
// ADD CONSTRAINT. Constraints of a table created in the same migration are
// declared inside its CREATE TABLE instead.
func (b *SQLiteBuilder) BuildAddConstraint(c *core.AddConstraint) (string, error) {
	return "", unsupportedSQLiteError("add constraint")
}
