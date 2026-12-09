package state

import (
	"maps"
	"sort"
	"strings"

	generator "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/runner"
)

// sortedKeys returns a map's keys in order so converted definitions, and the
// down migrations rendered from them, are deterministic.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// ToModelDefinitions converts state back to ModelDefinitions (for comparison)
func (s *SchemaState) ToModelDefinitions() []*generator.ModelDefinition {
	var defs []*generator.ModelDefinition
	for _, tableName := range sortedKeys(s.Tables) {
		tableState := s.Tables[tableName]
		if tableState.Name == runner.DefaultTable || tableState.Name == runner.DefaultTable+"_meta" {
			continue
		}
		def := &generator.ModelDefinition{
			Name:      tableState.Name,
			Fields:    []generator.FieldDefinition{},
			Relations: []generator.RelationDefinition{},
			Meta: generator.MetaDefinition{
				TableName:    tableState.Name,
				Extends:      tableState.Extends,
				TableComment: tableState.Comment,
				Indexes:      []generator.IndexDefinition{},
				Constraints:  []generator.ConstraintDefinition{},
			},
		}

		// Convert columns to fields
		fields := make(map[string]int, len(tableState.Columns))
		for _, colName := range sortedKeys(tableState.Columns) {
			colState := tableState.Columns[colName]
			field := generator.FieldDefinition{
				Name:          colState.Name,
				Type:          colState.Type,
				GoType:        colState.GoType,
				Required:      colState.Required,
				PrimaryKey:    colState.PrimaryKey,
				AutoIncrement: colState.AutoIncrement,
				Default:       colState.Default,
				Options:       maps.Clone(colState.Options),
			}
			if field.Options == nil {
				field.Options = make(map[string]interface{})
			}
			if colState.Unique {
				field.Options["unique"] = true
			}
			if colState.Comment != "" {
				field.Options[core.DBCommentOption] = colState.Comment
			} else {
				delete(field.Options, core.DBCommentOption)
			}
			fields[colName] = len(def.Fields)
			def.Fields = append(def.Fields, field)
		}

		// Convert indexes
		for _, idxName := range sortedKeys(tableState.Indexes) {
			idxState := tableState.Indexes[idxName]
			if idxState.Unique && len(idxState.Fields) == 1 && strings.HasPrefix(idxName, core.SQLiteFieldUniqueIndexPrefix) {
				if pos, ok := fields[idxState.Fields[0]]; ok {
					field := &def.Fields[pos]
					field.Options = maps.Clone(field.Options)
					field.Options["unique"] = true
					field.Options[core.SQLiteFieldUniqueIndexOption] = idxName
					continue
				}
			}
			def.Meta.Indexes = append(def.Meta.Indexes, generator.IndexDefinition{
				Name:   idxState.Name,
				Fields: idxState.Fields,
				Unique: idxState.Unique,
			})
		}

		// Convert foreign keys so regeneration does not re-add recorded ones.
		// To holds the target table and the actions hold their SQL form.
		for _, fkName := range sortedKeys(tableState.ForeignKeys) {
			fkState := tableState.ForeignKeys[fkName]
			def.Relations = append(def.Relations, generator.RelationDefinition{
				Name: fkState.Column,
				Type: "ForeignKey",
				To:   fkState.TargetTable,
				Options: map[string]interface{}{
					"on_delete": fkState.OnDelete,
					"on_update": fkState.OnUpdate,
				},
			})
		}

		// Convert constraints
		for _, constrName := range sortedKeys(tableState.Constraints) {
			constrState := tableState.Constraints[constrName]
			def.Meta.Constraints = append(def.Meta.Constraints, generator.ConstraintDefinition{
				Name:      constrState.Name,
				Type:      constrState.Type,
				Condition: constrState.Condition,
				Fields:    constrState.Fields,
			})
		}

		defs = append(defs, def)
	}
	return defs
}
