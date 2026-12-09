package generator

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"strings"

	identitymodels "github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/schema"
)

type extendsIssue struct {
	method  string
	message string
}

// ValidateExtends validates Meta.Extends declarations across parsed models.
func ValidateExtends(definitions []*ModelDefinition) error {
	for _, def := range definitions {
		issues := validateModelExtends(def)
		if len(issues) > 0 {
			return errors.New(issues[0].message)
		}
	}
	return nil
}

func (p *ASTParser) reportExtendsDiagnostics(def *ModelDefinition, metaMethod, fieldsMethod *ast.FuncDecl) {
	issues := validateModelExtends(def)
	for _, issue := range issues {
		pos := token.NoPos
		if issue.method == "Fields" && fieldsMethod != nil {
			pos = fieldsMethod.Pos()
		} else if metaMethod != nil {
			pos = metaMethod.Pos()
		}
		p.reportDiagnostic(pos, def.Name, issue.method, issue.message)
	}
}

func validateModelExtends(def *ModelDefinition) []extendsIssue {
	if def == nil || def.Meta.Extends == "" {
		return nil
	}

	table, ok := schema.ExtendableTables[def.Meta.Extends]
	if !ok {
		return []extendsIssue{{
			method:  "Meta",
			message: fmt.Sprintf("model %s: Meta.Extends %q is not supported (supported: identity.User)", def.Name, def.Meta.Extends),
		}}
	}

	var issues []extendsIssue
	if def.Meta.TableName != "" && def.Meta.TableName != table {
		issues = append(issues, extendsIssue{
			method:  "Meta",
			message: fmt.Sprintf("model %s: Meta.TableName %q does not match extended model %s table %q", def.Name, def.Meta.TableName, def.Meta.Extends, table),
		})
	}

	baseColumns := extendableBaseColumns(def.Meta.Extends)
	for _, field := range def.Fields {
		colName := field.Name
		if baseColumns[colName] {
			issues = append(issues, extendsIssue{
				method:  "Fields",
				message: fmt.Sprintf("model %s: field %q is already defined by %s", def.Name, colName, def.Meta.Extends),
			})
		} else if dbCol, ok := field.Options["db_column"].(string); ok && dbCol != "" && baseColumns[dbCol] {
			issues = append(issues, extendsIssue{
				method:  "Fields",
				message: fmt.Sprintf("model %s: field %q is already defined by %s", def.Name, dbCol, def.Meta.Extends),
			})
		}

		if field.Required && !fieldHasDefault(field) {
			issues = append(issues, extendsIssue{
				method:  "Fields",
				message: fmt.Sprintf("model %s: field %q must be nullable or have a default because it is added to an existing table", def.Name, field.Name),
			})
		}
	}

	return issues
}

// primaryKeyFields returns the primary key fields declared on def, prefixed by
// the inherited auto-increment int64 id primary key when def extends a
// supported framework model.
func primaryKeyFields(def *ModelDefinition) []FieldDefinition {
	if def == nil {
		return nil
	}
	var primaryKeys []FieldDefinition
	if def.Meta.Extends != "" {
		if _, ok := schema.ExtendableTables[def.Meta.Extends]; ok {
			primaryKeys = append(primaryKeys, FieldDefinition{
				Name:          "id",
				Type:          "Int64",
				GoType:        "int64",
				PrimaryKey:    true,
				AutoIncrement: true,
			})
		}
	}
	for _, f := range def.Fields {
		if f.PrimaryKey {
			primaryKeys = append(primaryKeys, f)
		}
	}
	return primaryKeys
}

func extendableBaseColumns(extends string) map[string]bool {
	cols := make(map[string]bool)
	switch extends {
	case schema.ExtendsIdentityUser:
		collectStructDBColumns(reflect.TypeOf(identitymodels.User{}), cols)
	}
	return cols
}

func collectStructDBColumns(t reflect.Type, cols map[string]bool) {
	if t == nil {
		return
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous {
			collectStructDBColumns(f.Type, cols)
		}
		col, _, _ := strings.Cut(f.Tag.Get("db"), ",")
		if col != "" && col != "-" {
			cols[col] = true
		}
	}
}

func fieldHasDefault(field FieldDefinition) bool {
	if field.Default != nil {
		return true
	}
	if dbDefault, ok := field.Options["db_default"].(string); ok && strings.TrimSpace(dbDefault) != "" {
		return true
	}
	if optionBool(field.Options, "auto_now") || optionBool(field.Options, "auto_now_add") || optionBool(field.Options, "generated") {
		return true
	}
	return false
}
