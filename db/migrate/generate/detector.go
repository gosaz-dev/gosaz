package generate

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/parse"
	"github.com/gosaz-dev/gosaz/db/migrate/sql"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/gosaz-dev/gosaz/utils"
)

// ChangeDetector detects changes between current and previous model states
type ChangeDetector interface {
	// DetectChanges compares current models to previous state and returns all changes
	DetectChanges(current, previous []*generator.ModelDefinition) ([]core.Change, error)
}

// Detector is the default implementation of ChangeDetector
type Detector struct {
	// driver, when set, lets the detector compare columns by the DDL the
	// driver's builder renders, so a model that still renders the recorded
	// column produces no change.
	driver core.Driver
}

type renameSpec struct {
	raw     string
	table   string
	oldName string
	newName string
	used    bool
}

type probableRename struct {
	table   string
	oldName string
	newName string
}

// NewDetector creates a new change detector
func NewDetector() ChangeDetector {
	return &Detector{}
}

// NewDetectorForDriver creates a change detector that compares columns by the
// DDL rendered for driver.
func NewDetectorForDriver(driver core.Driver) ChangeDetector {
	return &Detector{driver: driver}
}

// isForeignKeyRelation reports whether a relation type creates a foreign key
// constraint. Both the fluent (ForeignKey) and functional (ForeignKeyField)
// constructor names are accepted.
func isForeignKeyRelation(relationType string) bool {
	switch generator.NormalizeFieldType(relationType) {
	case "ForeignKey", "OneToOne":
		return true
	}
	return false
}

// DetectChanges compares current models to previous state and returns all changes
func (d *Detector) DetectChanges(current, previous []*generator.ModelDefinition) ([]core.Change, error) {
	// Preserve the original programmatic API's add/drop behavior. Migration
	// generation calls DetectChangesWithOptions and requires an explicit choice.
	return d.detectChanges(current, previous, true, nil)
}

// DetectChangesWithOptions compares states while applying makemigrations
// options, including explicit column rename decisions.
func (d *Detector) DetectChangesWithOptions(current, previous []*generator.ModelDefinition, opts GenerateOptions) ([]core.Change, error) {
	if opts.NoRename && len(opts.Renames) > 0 {
		return nil, fmt.Errorf("--rename and --no-rename cannot be used together")
	}
	renames, err := parseRenameSpecs(opts.Renames)
	if err != nil {
		return nil, err
	}
	return d.detectChanges(current, previous, opts.NoRename, renames)
}

// rejectCustomTypeChanges refuses an automatic PostgreSQL type change to or
// from a custom type, which needs a handwritten USING cast. It looks only at
// SQL types: the TypedField builder name does not survive replay from SQL.
func rejectCustomTypeChanges(changes []core.Change, driver core.Driver) error {
	for _, change := range changes {
		modify, ok := change.(*core.ModifyColumn)
		if !ok {
			continue
		}
		oldType := parse.CanonicalSQLType(sql.FieldSQLType(driver, modify.OldColumn))
		newType := parse.CanonicalSQLType(sql.FieldSQLType(driver, modify.NewColumn))
		if oldType == newType {
			continue
		}
		if !parse.IsBuiltInSQLType(oldType) || !parse.IsBuiltInSQLType(newType) {
			return fmt.Errorf("custom column type change %s.%s: %s -> %s needs a handwritten USING cast; write it in a SQL migration (saz makemigrations <name> --empty) and re-run",
				modify.Table, modify.NewColumn.Name, oldType, newType)
		}
	}
	return nil
}

func (d *Detector) detectChanges(current, previous []*generator.ModelDefinition, noRename bool, renames []*renameSpec) ([]core.Change, error) {
	if err := generator.ValidateRelationColumns(current); err != nil {
		return nil, err
	}
	var changes []core.Change
	var probableRenames []probableRename

	current = expandManyToManyTables(current)

	// Build maps for easier lookup
	currentMap := make(map[string]*generator.ModelDefinition)
	previousMap := make(map[string]*generator.ModelDefinition)

	for _, def := range current {
		tableName := getTableName(def)
		currentMap[tableName] = def
	}

	for _, def := range previous {
		tableName := getTableName(def)
		previousMap[tableName] = def
	}

	// Partition new vs existing tables so newly created tables are ordered with
	// referenced (parent) tables first, while existing tables stay alphabetical.
	newTables := make(map[string]*generator.ModelDefinition)
	for tableName, currentDef := range currentMap {
		if _, exists := previousMap[tableName]; !exists {
			newTables[tableName] = currentDef
		}
	}

	// Detect newly created tables in FK topological order (parents first, alphabetical ties).
	for _, tableName := range orderTablesByForeignKeys(newTables, current, false) {
		currentDef := newTables[tableName]
		if currentDef.Meta.Extends != "" {
			for _, field := range currentDef.Fields {
				if unique, _ := field.Options["unique"].(bool); d.driver.IsSQLite() && unique {
					// Keep the backing index name when the generator applies this
					// change directly to its cached state.
					field.Options = maps.Clone(field.Options)
					field.Options[core.SQLiteFieldUniqueIndexOption] = sql.SQLiteFieldUniqueIndexName(tableName, field)
				}
				changes = append(changes, &core.AddColumn{Table: tableName, Column: field})
				if d.supportsComments() {
					if comment := commentPtr(fieldComment(field)); comment != nil {
						changes = append(changes, &core.SetColumnComment{
							Table:   tableName,
							Column:  fieldPhysicalColumnName(field),
							Comment: comment,
						})
					}
				}
			}
		} else {
			// New table - create table and add all indexes/foreign keys
			changes = append(changes, &core.CreateTable{Table: currentDef})

			// Add table and column comments for new table on drivers that support them.
			if d.supportsComments() {
				if comment := commentPtr(currentDef.Meta.TableComment); comment != nil {
					changes = append(changes, &core.SetTableComment{
						Table:   tableName,
						Comment: comment,
					})
				}
				for _, field := range currentDef.Fields {
					if comment := commentPtr(fieldComment(field)); comment != nil {
						changes = append(changes, &core.SetColumnComment{
							Table:   tableName,
							Column:  fieldPhysicalColumnName(field),
							Comment: comment,
						})
					}
				}
			}
		}

		// Add indexes for new table
		for _, idx := range effectiveIndexes(tableName, currentDef) {
			changes = append(changes, &core.AddIndex{
				Table: tableName,
				Index: idx,
			})
		}

		// Add foreign keys for new table
		fkChanges, err := d.detectForeignKeyChanges(tableName, currentDef, nil, current)
		if err != nil {
			return nil, err
		}
		changes = append(changes, fkChanges...)

		// Add table constraints for new table
		for _, constr := range currentDef.Meta.Constraints {
			changes = append(changes, &core.AddConstraint{
				Table:      tableName,
				Constraint: constr,
			})
		}
	}

	// Detect changes on existing tables in deterministic alphabetical order.
	for _, tableName := range sortedKeys(currentMap) {
		previousDef, exists := previousMap[tableName]
		if exists && previousDef != nil {
			tableChanges, err := d.detectTableChanges(currentMap[tableName], previousDef, tableName, current, renames, &probableRenames)
			if err != nil {
				return nil, err
			}
			changes = append(changes, tableChanges...)
		}
	}

	// Detect dropped tables in reverse FK order (referencing/child tables first, alphabetical ties).
	droppedTables := make(map[string]*generator.ModelDefinition)
	for tableName, prevDef := range previousMap {
		if _, exists := currentMap[tableName]; !exists {
			droppedTables[tableName] = prevDef
		}
	}
	for _, tableName := range orderTablesByForeignKeys(droppedTables, previous, true) {
		prevDef := droppedTables[tableName]
		if prevDef != nil && prevDef.Meta.Extends != "" {
			fkChanges, err := d.detectForeignKeyChanges(tableName, &generator.ModelDefinition{}, prevDef, previous)
			if err != nil {
				return nil, err
			}
			changes = append(changes, fkChanges...)

			constraintChanges, err := d.detectConstraintChanges(tableName, nil, prevDef.Meta.Constraints)
			if err != nil {
				return nil, err
			}
			changes = append(changes, constraintChanges...)

			indexChanges, err := d.detectIndexChanges(tableName, nil, effectiveIndexes(tableName, prevDef))
			if err != nil {
				return nil, err
			}
			changes = append(changes, indexChanges...)

			prevFields := make(map[string]generator.FieldDefinition, len(prevDef.Fields))
			for _, field := range prevDef.Fields {
				prevFields[field.Name] = field
			}
			for _, name := range sortedKeys(prevFields) {
				field := prevFields[name]
				changes = append(changes, &core.DropColumn{
					Table:      tableName,
					ColumnName: name,
					Column:     &field,
				})
			}
			continue
		}
		changes = append(changes, &core.DropTable{
			Table:      tableName,
			Definition: prevDef,
		})
	}

	for _, rename := range renames {
		if !rename.used {
			return nil, fmt.Errorf("--rename %s does not match a dropped column and added column on table %s", rename.raw, rename.table)
		}
	}
	if !noRename && len(probableRenames) > 0 {
		sort.Slice(probableRenames, func(i, j int) bool {
			if probableRenames[i].table != probableRenames[j].table {
				return probableRenames[i].table < probableRenames[j].table
			}
			if probableRenames[i].oldName != probableRenames[j].oldName {
				return probableRenames[i].oldName < probableRenames[j].oldName
			}
			return probableRenames[i].newName < probableRenames[j].newName
		})
		messages := make([]string, 0, len(probableRenames))
		for _, rename := range probableRenames {
			messages = append(messages, fmt.Sprintf(
				"probable rename %s.%s -> %s.%s: pass --rename %s.%s:%s or --no-rename",
				rename.table, rename.oldName, rename.table, rename.newName,
				rename.table, rename.oldName, rename.newName,
			))
		}
		return nil, fmt.Errorf("%s", strings.Join(messages, "\n"))
	}

	// Every path that detects changes, previews included, refuses what
	// makemigrations cannot generate.
	if d.driver.IsPostgreSQL() {
		if err := rejectCustomTypeChanges(changes, d.driver); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

// detectTableChanges detects changes within a single table
func (d *Detector) detectTableChanges(current, previous *generator.ModelDefinition, tableName string, allDefs []*generator.ModelDefinition, renames []*renameSpec, probableRenames *[]probableRename) ([]core.Change, error) {
	var changes []core.Change

	// Detect column changes
	columnChanges, err := d.detectColumnChangesWithRenames(tableName, current.Fields, previous.Fields, renames, probableRenames)
	if err != nil {
		return nil, err
	}
	changes = append(changes, columnChanges...)

	// Detect table comment changes on drivers that support comments.
	if d.supportsComments() && current.Meta.TableComment != previous.Meta.TableComment {
		changes = append(changes, &core.SetTableComment{
			Table:      tableName,
			Comment:    commentPtr(current.Meta.TableComment),
			OldComment: commentPtr(previous.Meta.TableComment),
		})
	}

	// Detect index changes
	indexChanges, err := d.detectIndexChanges(
		tableName,
		effectiveIndexes(tableName, current),
		effectiveIndexes(tableName, previous),
	)
	if err != nil {
		return nil, err
	}
	changes = append(changes, indexChanges...)

	// Detect constraint changes
	constraintChanges, err := d.detectConstraintChanges(tableName, current.Meta.Constraints, previous.Meta.Constraints)
	if err != nil {
		return nil, err
	}
	changes = append(changes, constraintChanges...)

	// Detect foreign key changes
	fkChanges, err := d.detectForeignKeyChanges(tableName, current, previous, allDefs)
	if err != nil {
		return nil, err
	}
	changes = append(changes, fkChanges...)

	return changes, nil
}

func (d *Detector) detectColumnChangesWithRenames(tableName string, current, previous []generator.FieldDefinition, renames []*renameSpec, probableRenames *[]probableRename) ([]core.Change, error) {
	var changes []core.Change

	currentMap := make(map[string]generator.FieldDefinition)
	previousMap := make(map[string]generator.FieldDefinition)

	for _, field := range current {
		currentMap[field.Name] = field
	}

	for _, field := range previous {
		previousMap[field.Name] = field
	}

	addedNames := make([]string, 0)
	for _, name := range sortedKeys(currentMap) {
		if _, exists := previousMap[name]; !exists {
			addedNames = append(addedNames, name)
		}
	}
	droppedNames := make([]string, 0)
	for _, name := range sortedKeys(previousMap) {
		if _, exists := currentMap[name]; !exists {
			droppedNames = append(droppedNames, name)
		}
	}

	renamedOld := make(map[string]bool)
	renamedNew := make(map[string]bool)
	for _, rename := range renames {
		if rename.table != tableName {
			continue
		}
		oldField, oldDropped := previousMap[rename.oldName]
		newField, newAdded := currentMap[rename.newName]
		if !oldDropped || !newAdded || containsString(currentMap, rename.oldName) || containsString(previousMap, rename.newName) {
			return nil, fmt.Errorf("--rename %s does not match a dropped column and added column on table %s", rename.raw, tableName)
		}
		if d.fieldChanged(newField, oldField) {
			return nil, fmt.Errorf("--rename %s requires identical definitions for %s.%s and %s.%s", rename.raw, tableName, rename.oldName, tableName, rename.newName)
		}
		if renamedOld[rename.oldName] || renamedNew[rename.newName] {
			return nil, fmt.Errorf("--rename %s reuses a column in another rename", rename.raw)
		}
		renamedOld[rename.oldName] = true
		renamedNew[rename.newName] = true
		rename.used = true
		changes = append(changes, &core.RenameColumn{Table: tableName, OldName: rename.oldName, NewName: rename.newName})
		if d.supportsComments() {
			oldComment := fieldComment(oldField)
			newComment := fieldComment(newField)
			if newComment != oldComment {
				changes = append(changes, &core.SetColumnComment{
					Table:      tableName,
					Column:     fieldPhysicalColumnName(newField),
					Comment:    commentPtr(newComment),
					OldComment: commentPtr(oldComment),
				})
			}
		}
	}

	candidateNew := make(map[string]bool)
	for _, oldName := range droppedNames {
		if renamedOld[oldName] {
			continue
		}
		oldField := previousMap[oldName]
		for _, newName := range addedNames {
			if renamedNew[newName] || candidateNew[newName] || d.fieldChanged(currentMap[newName], oldField) {
				continue
			}
			candidateNew[newName] = true
			if probableRenames != nil {
				*probableRenames = append(*probableRenames, probableRename{table: tableName, oldName: oldName, newName: newName})
			}
			break
		}
	}

	// Keep the historic stable add-then-drop ordering for columns that were not
	// explicitly renamed.
	for _, name := range addedNames {
		if renamedNew[name] {
			continue
		}
		field := currentMap[name]
		if unique, _ := field.Options["unique"].(bool); d.driver.IsSQLite() && unique {
			// Keep the backing index name when the generator applies this
			// change directly to its cached state.
			field.Options = maps.Clone(field.Options)
			field.Options[core.SQLiteFieldUniqueIndexOption] = sql.SQLiteFieldUniqueIndexName(tableName, field)
		}
		changes = append(changes, &core.AddColumn{Table: tableName, Column: field})
		if d.supportsComments() {
			if comment := commentPtr(fieldComment(field)); comment != nil {
				changes = append(changes, &core.SetColumnComment{
					Table:   tableName,
					Column:  fieldPhysicalColumnName(field),
					Comment: comment,
				})
			}
		}
	}
	for _, name := range droppedNames {
		if renamedOld[name] {
			continue
		}
		field := previousMap[name]
		changes = append(changes, &core.DropColumn{Table: tableName, ColumnName: name, Column: &field})
	}

	// Detect modified columns
	for _, name := range sortedKeys(currentMap) {
		currentField := currentMap[name]
		if previousField, exists := previousMap[name]; exists {
			if d.fieldChanged(currentField, previousField) {
				changes = append(changes, &core.ModifyColumn{
					Table:     tableName,
					OldColumn: previousField,
					NewColumn: currentField,
				})
			}
			if d.supportsComments() {
				oldComment := fieldComment(previousField)
				newComment := fieldComment(currentField)
				if newComment != oldComment {
					changes = append(changes, &core.SetColumnComment{
						Table:      tableName,
						Column:     fieldPhysicalColumnName(currentField),
						Comment:    commentPtr(newComment),
						OldComment: commentPtr(oldComment),
					})
				}
			}
		}
	}

	return changes, nil
}

func parseRenameSpecs(values []string) ([]*renameSpec, error) {
	renames := make([]*renameSpec, 0, len(values))
	for _, value := range values {
		left, newName, hasSeparator := strings.Cut(value, ":")
		dot := strings.LastIndex(left, ".")
		if !hasSeparator || dot <= 0 || dot == len(left)-1 || newName == "" || strings.Contains(newName, ".") {
			return nil, fmt.Errorf("invalid --rename %q: expected table.old:new", value)
		}
		renames = append(renames, &renameSpec{raw: value, table: left[:dot], oldName: left[dot+1:], newName: newName})
	}
	sort.Slice(renames, func(i, j int) bool {
		if renames[i].table != renames[j].table {
			return renames[i].table < renames[j].table
		}
		if renames[i].oldName != renames[j].oldName {
			return renames[i].oldName < renames[j].oldName
		}
		return renames[i].newName < renames[j].newName
	})
	return renames, nil
}

func containsString[T any](values map[string]T, name string) bool {
	_, ok := values[name]
	return ok
}

// supportsComments reports whether the target driver stores table and column
// comments. SQLite has no COMMENT ON syntax, so comment changes are omitted.
func (d *Detector) supportsComments() bool {
	return !d.driver.IsSQLite()
}

func commentPtr(comment string) *string {
	if comment == "" {
		return nil
	}
	v := comment
	return &v
}

func fieldComment(field generator.FieldDefinition) string {
	comment, _ := field.Options[core.DBCommentOption].(string)
	return comment
}

func fieldPhysicalColumnName(field generator.FieldDefinition) string {
	if dbCol, ok := field.Options["db_column"].(string); ok && dbCol != "" {
		return dbCol
	}
	return field.Name
}

// fieldChanged checks if a field has changed
func (d *Detector) fieldChanged(current, previous generator.FieldDefinition) bool {
	if same, ok := d.compareColumnDDL(current, previous); ok {
		return !same
	}
	if generator.NormalizeFieldType(current.Type) != generator.NormalizeFieldType(previous.Type) {
		return true
	}
	if current.Required != previous.Required {
		return true
	}
	if current.PrimaryKey != previous.PrimaryKey {
		return true
	}
	if current.AutoIncrement != previous.AutoIncrement {
		return true
	}
	// Use reflect.DeepEqual for default value comparison
	if !reflect.DeepEqual(current.Default, previous.Default) {
		return true
	}
	// Only compare schema-relevant options that affect DDL
	schemaOptionKeys := []string{
		"max_length",
		"max_digits",
		"decimal_places",
		core.DBTypeOption,
		"db_column",
		"db_default",
		"generated",
		"generated_expr",
		"generated_stored",
	}
	for _, key := range schemaOptionKeys {
		currVal, currHas := current.Options[key]
		prevVal, prevHas := previous.Options[key]
		if currHas != prevHas {
			if currHas && isZeroOrNil(currVal) && !prevHas {
				continue
			}
			if prevHas && isZeroOrNil(prevVal) && !currHas {
				continue
			}
			return true
		}
		if currHas && prevHas && !reflect.DeepEqual(currVal, prevVal) {
			return true
		}
	}
	return false
}

func isZeroOrNil(v interface{}) bool {
	if v == nil {
		return true
	}
	switch val := v.(type) {
	case int:
		return val == 0
	case string:
		return val == ""
	case bool:
		return !val
	default:
		return false
	}
}

// detectIndexChanges detects index changes
func (d *Detector) detectIndexChanges(tableName string, current, previous []generator.IndexDefinition) ([]core.Change, error) {
	var changes []core.Change

	currentMap := make(map[string]generator.IndexDefinition)
	previousMap := make(map[string]generator.IndexDefinition)

	for _, idx := range current {
		idxName := idx.Name
		if idxName == "" {
			idxName = fmt.Sprintf("idx_%s_%s", tableName, strings.Join(idx.Fields, "_"))
		}
		currentMap[idxName] = idx
	}

	for _, idx := range previous {
		idxName := idx.Name
		if idxName == "" {
			idxName = fmt.Sprintf("idx_%s_%s", tableName, strings.Join(idx.Fields, "_"))
		}
		previousMap[idxName] = idx
	}

	// Detect new indexes
	for _, name := range sortedKeys(currentMap) {
		idx := currentMap[name]
		if _, exists := previousMap[name]; !exists {
			changes = append(changes, &core.AddIndex{
				Table: tableName,
				Index: idx,
			})
		} else {
			// Check if index changed
			prevIdx := previousMap[name]
			if d.indexChanged(idx, prevIdx) {
				changes = append(changes, &core.ModifyIndex{
					Table:    tableName,
					OldIndex: prevIdx,
					NewIndex: idx,
				})
			}
		}
	}

	// Detect dropped indexes
	for _, name := range sortedKeys(previousMap) {
		if _, exists := currentMap[name]; !exists {
			prevIdx := previousMap[name]
			if prevIdx.Name == "" {
				prevIdx.Name = name
			}
			changes = append(changes, &core.DropIndex{
				Table:     tableName,
				IndexName: name,
				Index:     &prevIdx,
			})
		}
	}

	return changes, nil
}

// indexChanged checks if an index has changed
func (d *Detector) indexChanged(current, previous generator.IndexDefinition) bool {
	if current.Unique != previous.Unique {
		return true
	}
	if len(current.Fields) != len(previous.Fields) {
		return true
	}
	for i, field := range current.Fields {
		if field != previous.Fields[i] {
			return true
		}
	}
	return false
}

// compareColumnDDL reports whether both fields render to the same column DDL
// for the detector's driver. Fields reconstructed from migration files carry
// their recorded SQL type, so an unchanged model compares equal even when its
// builder name (StringField) differs from the name inferred from SQL (String),
// and a real DDL change (such as UNIQUE, AutoNowAdd, or REAL -> DOUBLE PRECISION)
// compares unequal. The second return value is false when no driver is set or
// rendering fails, so callers can fall back to structural field comparison.
func (d *Detector) compareColumnDDL(current, previous generator.FieldDefinition) (bool, bool) {
	if d.driver == "" {
		return false, false
	}
	// ColumnDefinition includes the physical column name. A rename comparison
	// must compare every other rendered attribute while deliberately ignoring it.
	current = canonicalColumn(d.driver, current)
	previous = canonicalColumn(d.driver, previous)
	current.Name = "__gosaz_rename_comparison__"
	previous.Name = "__gosaz_rename_comparison__"
	currentDDL, err := sql.ColumnDefinition(d.driver, current)
	if err != nil {
		return false, false
	}
	previousDDL, err := sql.ColumnDefinition(d.driver, previous)
	if err != nil {
		return false, false
	}
	return normalizeDDL(currentDDL) == normalizeDDL(previousDDL), true
}

// normalizeDDL upper-cases DDL and collapses its whitespace outside quoted
// literals and identifiers, which it keeps exactly, so a default that changes
// only in case or spacing still compares unequal.
func normalizeDDL(ddl string) string {
	var b strings.Builder
	var quote rune
	pendingSpace := false
	for _, r := range ddl {
		if quote != 0 {
			b.WriteRune(r)
			if r == quote {
				quote = 0
			}
			continue
		}
		if unicode.IsSpace(r) {
			pendingSpace = b.Len() > 0
			continue
		}
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		if r == '\'' || r == '"' {
			quote = r
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

// canonicalColumn states the nullability AutoNowAdd implies explicitly, so the
// builder renders NOT NULL in the same position as for a column read back from
// SQL, where it is an ordinary required field. Declared SQL types are spelled
// canonically for driver.
func canonicalColumn(driver core.Driver, field generator.FieldDefinition) generator.FieldDefinition {
	if autoNowAdd, ok := field.Options["auto_now_add"].(bool); ok && autoNowAdd && !field.PrimaryKey {
		field.Required = true
	}
	var options map[string]interface{}
	for _, key := range []string{core.DBTypeOption, core.SQLTypeOption, core.SQLiteTypeOption} {
		value, ok := field.Options[key].(string)
		if !ok || value == "" {
			continue
		}
		if options == nil {
			options = maps.Clone(field.Options)
		}
		options[key] = parse.CanonicalSQLTypeFor(driver, value)
	}
	if options != nil {
		field.Options = options
	}
	return field
}

// detectForeignKeyChanges detects foreign key changes
func (d *Detector) detectForeignKeyChanges(tableName string, current, previous *generator.ModelDefinition, allDefs []*generator.ModelDefinition) ([]core.Change, error) {
	var changes []core.Change

	currentMap := make(map[string]generator.RelationDefinition)
	previousMap := make(map[string]generator.RelationDefinition)

	for _, rel := range current.Relations {
		if isForeignKeyRelation(rel.Type) {
			currentMap[rel.Name] = rel
		}
	}

	if previous != nil {
		for _, rel := range previous.Relations {
			if isForeignKeyRelation(rel.Type) {
				previousMap[rel.Name] = rel
			}
		}
	}

	for _, name := range sortedKeys(currentMap) {
		rel := currentMap[name]
		targetTable := findTargetTable(rel.To, allDefs)
		if targetTable == "" {
			return nil, fmt.Errorf("foreign key %s.%s references unresolved model %q", tableName, rel.Name, rel.To)
		}
		prevRel, exists := previousMap[name]
		if !exists {
			changes = append(changes, &core.AddForeignKey{
				Table:       tableName,
				Relation:    rel,
				TargetTable: targetTable,
			})
			continue
		}
		oldTargetTable := resolveTargetTable(prevRel.To, allDefs)
		if d.relationChanged(rel, prevRel, targetTable, oldTargetTable) {
			changes = append(changes, &core.ModifyForeignKey{
				Table:          tableName,
				OldFK:          prevRel,
				NewFK:          rel,
				TargetTable:    targetTable,
				OldTargetTable: oldTargetTable,
			})
		}
	}

	// Detect dropped foreign keys
	for _, name := range sortedKeys(previousMap) {
		if _, exists := currentMap[name]; !exists {
			prevRel := previousMap[name]
			changes = append(changes, &core.DropForeignKey{
				Table:       tableName,
				FKName:      fmt.Sprintf("fk_%s_%s", tableName, name),
				Relation:    &prevRel,
				TargetTable: resolveTargetTable(prevRel.To, allDefs),
			})
		}
	}

	return changes, nil
}

// relationChanged checks if a relation has changed. Targets are compared as
// table names and referential actions as the SQL they render to, because
// relations reconstructed from migration files carry table names and SQL
// actions while model relations carry model names and cascade constants.
func (d *Detector) relationChanged(current, previous generator.RelationDefinition, currentTarget, previousTarget string) bool {
	if currentTarget != previousTarget {
		return true
	}
	currentOnDelete, _ := current.Options["on_delete"].(string)
	previousOnDelete, _ := previous.Options["on_delete"].(string)
	if sql.CascadeAction(currentOnDelete) != sql.CascadeAction(previousOnDelete) {
		return true
	}
	currentOnUpdate, _ := current.Options["on_update"].(string)
	previousOnUpdate, _ := previous.Options["on_update"].(string)
	return sql.CascadeAction(currentOnUpdate) != sql.CascadeAction(previousOnUpdate)
}

// resolveTargetTable returns the table for a relation target given as either a
// model name or, for relations reconstructed from migrations, a table name.
func resolveTargetTable(target string, allDefs []*generator.ModelDefinition) string {
	if table := findTargetTable(target, allDefs); table != "" {
		return table
	}
	return target
}

// detectConstraintChanges detects constraint changes
func (d *Detector) detectConstraintChanges(tableName string, current, previous []generator.ConstraintDefinition) ([]core.Change, error) {
	var changes []core.Change

	currentMap := make(map[string]generator.ConstraintDefinition)
	previousMap := make(map[string]generator.ConstraintDefinition)

	for _, constr := range current {
		currentMap[constr.Name] = constr
	}

	for _, constr := range previous {
		previousMap[constr.Name] = constr
	}

	// Detect new constraints, and changed ones, which are dropped and re-added
	for _, name := range sortedKeys(currentMap) {
		constr := currentMap[name]
		prevConstr, exists := previousMap[name]
		if exists && !constraintChanged(constr, prevConstr) {
			continue
		}
		if exists {
			changes = append(changes, &core.DropConstraint{
				Table:          tableName,
				ConstraintName: name,
				Constraint:     &prevConstr,
			})
		}
		changes = append(changes, &core.AddConstraint{
			Table:      tableName,
			Constraint: constr,
		})
	}

	// Detect dropped constraints
	for _, name := range sortedKeys(previousMap) {
		if _, exists := currentMap[name]; !exists {
			prevConstr := previousMap[name]
			changes = append(changes, &core.DropConstraint{
				Table:          tableName,
				ConstraintName: name,
				Constraint:     &prevConstr,
			})
		}
	}

	return changes, nil
}

// constraintChanged reports whether a constraint's type, condition or fields
// changed. Conditions compare as normalized SQL, so a constraint read back
// from a migration file equals the model's unchanged one.
func constraintChanged(current, previous generator.ConstraintDefinition) bool {
	if !strings.EqualFold(current.Type, previous.Type) {
		return true
	}
	if normalizeDDL(current.Condition) != normalizeDDL(previous.Condition) {
		return true
	}
	return !reflect.DeepEqual(nonNil(current.Fields), nonNil(previous.Fields))
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// sortedKeys returns a map's keys in order, so detected changes, and the
// migration SQL written from them, do not depend on map iteration order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// getTableName gets the table name from a model definition
func getTableName(def *generator.ModelDefinition) string {
	if def.Meta.Extends != "" {
		if table, ok := schema.ExtendableTables[def.Meta.Extends]; ok {
			return table
		}
	}
	if def.Meta.TableName != "" {
		return def.Meta.TableName
	}
	return fmt.Sprintf("%ss", toSnakeCase(def.Name))
}

// orderTablesByForeignKeys returns table names from tables ordered by foreign
// key dependencies, breaking ties alphabetically. When childrenFirst is false,
// referenced (parent) tables come before referencing (child) tables (suitable
// for CREATE TABLE); when childrenFirst is true, referencing tables come first
// (suitable for DROP TABLE). Self-references are ignored and cycles are broken
// deterministically in alphabetical order.
func orderTablesByForeignKeys(tables map[string]*generator.ModelDefinition, allDefs []*generator.ModelDefinition, childrenFirst bool) []string {
	names := sortedKeys(tables)
	if len(names) <= 1 {
		return names
	}

	inDegree := make(map[string]int, len(names))
	dependents := make(map[string][]string, len(names))
	for _, tableName := range names {
		def := tables[tableName]
		if def == nil {
			continue
		}
		seenTargets := make(map[string]bool)
		for _, rel := range def.Relations {
			if !isForeignKeyRelation(rel.Type) {
				continue
			}
			target := findTargetTable(rel.To, allDefs)
			if target == "" || target == tableName {
				continue
			}
			if _, inSet := tables[target]; !inSet {
				continue
			}
			if seenTargets[target] {
				continue
			}
			seenTargets[target] = true
			if childrenFirst {
				// child (tableName) must come before parent (target)
				inDegree[target]++
				dependents[tableName] = append(dependents[tableName], target)
			} else {
				// parent (target) must come before child (tableName)
				inDegree[tableName]++
				dependents[target] = append(dependents[target], tableName)
			}
		}
	}

	ready := make([]string, 0, len(names))
	for _, name := range names {
		if inDegree[name] == 0 {
			ready = append(ready, name)
		}
	}

	ordered := make([]string, 0, len(names))
	emitted := make(map[string]bool, len(names))
	for len(ordered) < len(names) {
		if len(ready) == 0 {
			// Cycle: pick the lexicographically smallest remaining table.
			for _, name := range names {
				if !emitted[name] {
					ready = append(ready, name)
					break
				}
			}
		}
		next := ready[0]
		ready = ready[1:]
		if emitted[next] {
			continue
		}
		emitted[next] = true
		ordered = append(ordered, next)
		for _, dep := range dependents[next] {
			if emitted[dep] {
				continue
			}
			inDegree[dep]--
			if inDegree[dep] == 0 {
				idx, _ := slices.BinarySearch(ready, dep)
				ready = slices.Insert(ready, idx, dep)
			}
		}
	}
	return ordered
}

// identityModelTables maps the model types in identity/models to tables
// owned by the separate identity/migrations stream.
var identityModelTables = map[string]string{ // #nosec G101 -- table names, not credentials
	"user":                   "users",
	"group":                  "groups",
	"permission":             "permissions",
	"usersession":            "user_sessions",
	"emailverificationtoken": "email_verification_tokens",
	"passwordresettoken":     "password_reset_tokens",
}

// findTargetTable resolves application models before built-in identity models.
func findTargetTable(targetModel string, allDefs []*generator.ModelDefinition) string {
	for _, def := range allDefs {
		if strings.EqualFold(def.Name, targetModel) || strings.EqualFold(getTableName(def), targetModel) {
			return getTableName(def)
		}
	}
	return identityModelTables[strings.TrimPrefix(strings.ToLower(targetModel), "identity.")]
}

// toSnakeCase converts CamelCase to snake_case
func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return string(result)
}

func indexSignature(fields []string, unique bool) string {
	return fmt.Sprintf("%t:%s", unique, strings.Join(fields, ","))
}

// effectiveIndexes returns Meta.Indexes plus indexes derived from field-level
// db_index and Meta.UniqueTogether, deduplicated by name and (unique, fields).
func effectiveIndexes(tableName string, def *generator.ModelDefinition) []generator.IndexDefinition {
	if def == nil {
		return nil
	}
	indexes := make([]generator.IndexDefinition, 0, len(def.Meta.Indexes))
	seenNames := make(map[string]bool)
	seenSigs := make(map[string]bool)

	for _, idx := range def.Meta.Indexes {
		name := idx.Name
		if name == "" {
			name = fmt.Sprintf("idx_%s_%s", tableName, strings.Join(idx.Fields, "_"))
		}
		seenNames[name] = true
		seenSigs[indexSignature(idx.Fields, idx.Unique)] = true
		indexes = append(indexes, idx)
	}

	for _, field := range def.Fields {
		dbIdx, _ := field.Options["db_index"].(bool)
		if !dbIdx {
			continue
		}
		colName := field.Name
		if dbCol, ok := field.Options["db_column"].(string); ok && dbCol != "" {
			colName = dbCol
		}
		name := fmt.Sprintf("idx_%s_%s", tableName, colName)
		sig := indexSignature([]string{colName}, false)
		if seenNames[name] || seenSigs[sig] {
			continue
		}
		seenNames[name] = true
		seenSigs[sig] = true
		indexes = append(indexes, generator.IndexDefinition{
			Name:   name,
			Fields: []string{colName},
			Unique: false,
		})
	}

	for _, fields := range def.Meta.UniqueTogether {
		if len(fields) == 0 {
			continue
		}
		name := fmt.Sprintf("uniq_%s_%s", tableName, strings.Join(fields, "_"))
		sig := indexSignature(fields, true)
		if seenNames[name] || seenSigs[sig] {
			continue
		}
		seenNames[name] = true
		seenSigs[sig] = true
		indexes = append(indexes, generator.IndexDefinition{
			Name:   name,
			Fields: append([]string(nil), fields...),
			Unique: true,
		})
	}

	return indexes
}

// expandManyToManyTables synthesizes join-table ModelDefinitions for ManyToMany
// relations unless an explicit Through model already exists in defs.
func expandManyToManyTables(defs []*generator.ModelDefinition) []*generator.ModelDefinition {
	existingTables := make(map[string]bool, len(defs))
	modelsByName := make(map[string]*generator.ModelDefinition, len(defs))
	for _, def := range defs {
		existingTables[getTableName(def)] = true
		modelsByName[strings.ToLower(def.Name)] = def
	}

	out := make([]*generator.ModelDefinition, 0, len(defs))
	out = append(out, defs...)
	addedTables := make(map[string]bool)

	for _, def := range defs {
		sourceTable := getTableName(def)
		for _, rel := range def.Relations {
			if generator.NormalizeFieldType(rel.Type) != "ManyToMany" {
				continue
			}
			targetDef := modelsByName[strings.ToLower(rel.To)]
			if targetDef == nil {
				continue
			}
			joinTable, _ := rel.Options["through"].(string)
			if joinTable == "" {
				joinTable = sourceTable + "_" + utils.ToSnake(rel.Name)
			}
			if existingTables[joinTable] || addedTables[joinTable] {
				continue
			}
			addedTables[joinTable] = true

			sourceCol := utils.ToSnake(def.Name) + "_id"
			targetCol := utils.ToSnake(targetDef.Name) + "_id"
			if sourceCol == targetCol {
				sourceCol = "from_" + sourceCol
				targetCol = "to_" + targetCol
			}

			out = append(out, &generator.ModelDefinition{
				Name: joinTable,
				Meta: generator.MetaDefinition{
					TableName: joinTable,
					Indexes: []generator.IndexDefinition{
						{
							Name:   fmt.Sprintf("uniq_%s_%s_%s", joinTable, sourceCol, targetCol),
							Fields: []string{sourceCol, targetCol},
							Unique: true,
						},
						{
							Name:   fmt.Sprintf("idx_%s_%s", joinTable, targetCol),
							Fields: []string{targetCol},
							Unique: false,
						},
					},
				},
				Fields: []generator.FieldDefinition{
					{
						Name:          "id",
						Type:          "Int64Field",
						GoType:        "int64",
						PrimaryKey:    true,
						AutoIncrement: true,
						Required:      true,
					},
					{
						Name:     sourceCol,
						Type:     "Int64Field",
						GoType:   "int64",
						Required: true,
					},
					{
						Name:     targetCol,
						Type:     "Int64Field",
						GoType:   "int64",
						Required: true,
					},
				},
				Relations: []generator.RelationDefinition{
					{
						Name:    sourceCol,
						Type:    "ForeignKeyField",
						To:      def.Name,
						Options: map[string]interface{}{"on_delete": "CASCADE"},
					},
					{
						Name:    targetCol,
						Type:    "ForeignKeyField",
						To:      targetDef.Name,
						Options: map[string]interface{}{"on_delete": "CASCADE"},
					},
				},
			})
		}
	}

	return out
}
