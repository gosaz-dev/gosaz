package generator

import (
	"fmt"
	"slices"
	"strings"
)

// ValidateRelationColumns checks the fields that store foreign-key values.
func ValidateRelationColumns(definitions []*ModelDefinition) error {
	for _, model := range definitions {
		for _, relation := range model.Relations {
			switch NormalizeFieldType(relation.Type) {
			case "ForeignKey", "OneToOne":
			default:
				continue
			}

			primaryType := relationPrimaryType(relation.To, definitions)
			builder := relationBuilderName(relation.Type)
			index := slices.IndexFunc(model.Fields, func(field FieldDefinition) bool {
				return field.Name == relation.Name
			})
			if index < 0 {
				if primaryType == "" {
					return fmt.Errorf("%s.%s: %s %q has no column; add a field named %q to Fields() with the target primary key type",
						model.Name, relation.Name, builder, relation.Name, relation.Name)
				}
				return fmt.Errorf("%s.%s: %s %q has no column; add schema.%sField(%q) to Fields()",
					model.Name, relation.Name, builder, relation.Name, primaryType, relation.Name)
			}

			fieldType := relationKeyType(model.Fields[index])
			if primaryType != "" && fieldType != "" && fieldType != primaryType {
				return fmt.Errorf("%s.%s: %s %q uses schema.%sField in Fields(); use schema.%sField(%q) to match the primary key of %q",
					model.Name, relation.Name, builder, relation.Name, fieldType, primaryType, relation.Name, relation.To)
			}
		}
	}
	return nil
}

func relationPrimaryType(target string, definitions []*ModelDefinition) string {
	var model *ModelDefinition
	for _, candidate := range definitions {
		if !strings.EqualFold(candidate.Name, target) && !strings.EqualFold(candidate.Meta.TableName, target) {
			continue
		}
		if model != nil {
			return ""
		}
		model = candidate
	}
	if model == nil {
		return ""
	}
	var primary *FieldDefinition
	for i := range model.Fields {
		if !model.Fields[i].PrimaryKey {
			continue
		}
		if primary != nil {
			return ""
		}
		primary = &model.Fields[i]
	}
	if primary != nil {
		switch keyType := relationKeyType(*primary); keyType {
		case "Int64", "UUID":
			return keyType
		}
	}
	return ""
}

func relationKeyType(field FieldDefinition) string {
	// Explicit SQL types and custom fields can change the storage type.
	if field.Options["db_type"] != nil || field.Options["sql_type"] != nil {
		return ""
	}
	switch fieldType := NormalizeFieldType(field.Type); fieldType {
	case "Int":
		return "Int64"
	case "Int64", "Int32", "UUID", "String", "Text", "Bool", "Time", "Date", "DateTime",
		"Email", "URL", "JSON", "Bytes", "Float64", "Float32", "Decimal":
		return fieldType
	default:
		return ""
	}
}
