package orm

import (
	"database/sql"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/utils"
)

// scanRows scans rows into model instances
func (qs *BaseQuerySet[T]) scanRows(rows *sql.Rows) ([]*T, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	// Build column-to-field mapping from schema
	fieldMap := qs.buildFieldMap(columns)

	var results []*T
	for rows.Next() {
		instance := new(T)
		scanArgs, postScan := qs.prepareScanArgs(instance, columns, fieldMap)

		if err := rows.Scan(scanArgs...); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// Post-process related fields
		if postScan != nil {
			if err := postScan(); err != nil {
				return nil, fmt.Errorf("failed to populate scanned row: %w", err)
			}
		}

		results = append(results, instance)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return results, nil
}

type scanField struct {
	fieldInfo    *FieldInfo
	relationName string
}

// buildFieldMap creates a mapping from column names to field info
func (qs *BaseQuerySet[T]) buildFieldMap(columns []string) map[string]scanField {
	fieldMap := make(map[string]scanField)
	for _, col := range columns {
		// Check related columns first (Relation__Column)
		if strings.Contains(col, "__") {
			parts := strings.SplitN(col, "__", 2)
			relName := parts[0]
			relCol := parts[1]

			rel := qs.schema.GetRelation(relName)
			if rel == nil {
				continue
			}

			if !qs.joinMap[relName] && !qs.joinMap[rel.Name] && !qs.joinMap[strings.ToLower(rel.Name)] && !qs.joinMap[rel.TargetModel] && !qs.joinMap[strings.ToLower(rel.TargetModel)] {
				// Might be a manual alias or something else, skip relation logic
				continue
			}

			targetSchema, err := GetModelSchemaByName(rel.TargetModel)
			if err != nil {
				continue
			}

			// Find field in target schema
			var targetField *FieldInfo
			for i := range targetSchema.Fields {
				f := &targetSchema.Fields[i]
				if strings.EqualFold(f.DBColumn, relCol) || strings.EqualFold(f.Name, relCol) {
					targetField = f
					break
				}
			}

			if targetField != nil {
				fieldMap[col] = scanField{
					fieldInfo:    targetField,
					relationName: rel.Name,
				}
				continue
			}
		}

		for i := range qs.schema.Fields {
			field := &qs.schema.Fields[i]
			if strings.EqualFold(field.DBColumn, col) || strings.EqualFold(field.Name, col) {
				fieldMap[col] = scanField{fieldInfo: field}
				break
			}
		}
	}
	return fieldMap
}

// prepareScanArgs prepares scan arguments using schema
func (qs *BaseQuerySet[T]) prepareScanArgs(instance *T, columns []string, fieldMap map[string]scanField) ([]interface{}, func() error) {
	scanArgs := make([]interface{}, len(columns))
	instanceValue := reflect.ValueOf(instance).Elem()

	// Map relationName -> map[fieldName]holder
	relatedHolders := make(map[string]map[string]*interface{})
	// Track optional local fields scanned into holders
	type localHolder struct {
		field  reflect.Value
		holder *interface{}
		column string
	}
	localHolders := make([]localHolder, 0)

	for i, col := range columns {
		info, ok := fieldMap[col]
		if !ok {
			var val interface{}
			scanArgs[i] = &val
			continue
		}

		if info.relationName != "" {
			// Related field
			holder := new(interface{})
			scanArgs[i] = holder

			if relatedHolders[info.relationName] == nil {
				relatedHolders[info.relationName] = make(map[string]*interface{})
			}
			relatedHolders[info.relationName][info.fieldInfo.Name] = holder
		} else {
			// Local field
			var field reflect.Value
			if info.fieldInfo.StructFieldName != "" {
				field = instanceValue.FieldByName(info.fieldInfo.StructFieldName)
			} else {
				field = instanceValue.FieldByName(info.fieldInfo.Name)
				if !field.IsValid() {
					field = instanceValue.FieldByName(utils.ToPascal(info.fieldInfo.Name))
				}
			}
			if field.IsValid() && field.CanSet() {
				if scanner := customScannerTarget(info.fieldInfo, field); scanner != nil {
					scanArgs[i] = scanner
					continue
				}
				// For optional fields, scan into a holder to tolerate NULLs
				if !info.fieldInfo.Required && field.Kind() != reflect.Ptr {
					holder := new(interface{})
					scanArgs[i] = holder
					localHolders = append(localHolders, localHolder{field: field, holder: holder, column: col})
				} else {
					scanArgs[i] = field.Addr().Interface()
				}
			} else {
				var val interface{}
				scanArgs[i] = &val
			}
		}
	}

	postScan := func() error {
		// Populate optional local fields from holders
		for _, lh := range localHolders {
			if lh.holder == nil || *lh.holder == nil {
				continue
			}
			if err := setFieldValue(lh.field, *lh.holder); err != nil {
				return fmt.Errorf("scan column %s: %w", lh.column, err)
			}
		}

		for relName, fields := range relatedHolders {
			rel := qs.schema.GetRelation(relName)
			if rel == nil {
				continue
			}

			targetSchema, err := GetModelSchemaByName(rel.TargetModel)
			if err != nil {
				continue
			}

			// Check PK
			pkField := targetSchema.PrimaryKey
			// Find holder for PK
			var pkFieldName string
			for _, f := range targetSchema.Fields {
				if f.DBColumn == pkField {
					pkFieldName = f.Name
					break
				}
			}

			pkHolder, ok := fields[pkFieldName]
			if !ok || pkHolder == nil || *pkHolder == nil {
				continue // No PK -> relation is nil
			}

			// Locate relation field on instance struct
			relField := instanceValue.FieldByName(relName)
			if !relField.IsValid() {
				relField = instanceValue.FieldByName(utils.ToPascal(relName))
			}
			if !relField.IsValid() && rel != nil {
				relField = instanceValue.FieldByName(rel.TargetModel)
				if !relField.IsValid() {
					relField = instanceValue.FieldByName(utils.ToPascal(rel.TargetModel))
				}
			}
			if !relField.IsValid() {
				trimmed := strings.TrimSuffix(strings.TrimSuffix(relName, "_id"), "ID")
				relField = instanceValue.FieldByName(utils.ToPascal(trimmed))
			}

			if relField.IsValid() && relField.CanSet() {
				var nestedVal reflect.Value
				if relField.Kind() == reflect.Ptr {
					val := reflect.New(relField.Type().Elem())
					relField.Set(val)
					nestedVal = val.Elem()
				} else if relField.Kind() == reflect.Struct {
					nestedVal = relField
				} else {
					continue
				}

				// Populate fields
				for fName, holder := range fields {
					if holder == nil {
						continue
					}

					fInfo := targetSchema.GetField(fName)
					if fInfo == nil {
						continue
					}

					structField := nestedVal.FieldByName(fInfo.Name)
					if fInfo.StructFieldName != "" {
						structField = nestedVal.FieldByName(fInfo.StructFieldName)
					}
					if !structField.IsValid() {
						structField = nestedVal.FieldByName(utils.ToPascal(fInfo.Name))
					}

					if structField.IsValid() && structField.CanSet() {
						// The joined row exists, so a custom column scans NULL
						// exactly like a direct load does.
						if scanner := customScannerTarget(fInfo, structField); scanner != nil {
							if err := scanner.Scan(*holder); err != nil {
								return fmt.Errorf("scan related field %s.%s: %w", relName, fName, err)
							}
							continue
						}
						if err := setFieldValue(structField, *holder); err != nil {
							return fmt.Errorf("scan related field %s.%s: %w", relName, fName, err)
						}
					}
				}
			}
		}
		return nil
	}

	return scanArgs, postScan
}

// customScannerTarget returns the scan destination of a custom
// (schema.TypedField) column. Other fields keep the ordinary conversion path
// even when their type implements sql.Scanner.
func customScannerTarget(info *FieldInfo, field reflect.Value) sql.Scanner {
	if info == nil || !info.Custom {
		return nil
	}
	return scannerTarget(field)
}

// scannerTarget returns a database/sql scan destination that preserves the
// struct field's Scanner implementation. Pointer fields need a small adapter
// so a non-NULL value can allocate T before calling (*T).Scan.
func scannerTarget(field reflect.Value) sql.Scanner {
	if field.CanAddr() {
		if scanner, ok := field.Addr().Interface().(sql.Scanner); ok {
			return scanner
		}
	}
	if field.Kind() != reflect.Ptr || !field.CanSet() {
		return nil
	}
	targetType := field.Type().Elem()
	if !reflect.PointerTo(targetType).Implements(reflect.TypeOf((*sql.Scanner)(nil)).Elem()) {
		return nil
	}
	return &nullableScannerTarget{field: field}
}

type nullableScannerTarget struct {
	field reflect.Value
}

func (target *nullableScannerTarget) Scan(src interface{}) error {
	if src == nil {
		target.field.Set(reflect.Zero(target.field.Type()))
		return nil
	}
	value := reflect.New(target.field.Type().Elem())
	scanner := value.Interface().(sql.Scanner)
	if err := scanner.Scan(src); err != nil {
		return err
	}
	target.field.Set(value)
	return nil
}

// setFieldValue assigns a held column value using the model's field type.
func setFieldValue(field reflect.Value, value any) error {
	if value == nil {
		if field.Kind() == reflect.Ptr {
			field.SetZero()
		}
		return nil
	}

	val := reflect.ValueOf(value)
	if val.CanConvert(field.Type()) {
		field.Set(val.Convert(field.Type()))
		return nil
	}
	if field.Kind() == reflect.Ptr {
		elem := reflect.New(field.Type().Elem())
		if err := setFieldValue(elem.Elem(), value); err != nil {
			return err
		}
		field.Set(elem)
		return nil
	}

	raw := value
	if b, ok := value.([]byte); ok {
		raw = string(b)
	}

	switch field.Kind() {
	case reflect.String:
		switch v := raw.(type) {
		case string:
			field.SetString(v)
			return nil
		case time.Time:
			field.SetString(v.Format(time.RFC3339Nano))
			return nil
		}
	case reflect.Slice:
		if field.Type().Elem().Kind() == reflect.Uint8 {
			if t, ok := value.(time.Time); ok {
				field.SetBytes([]byte(t.Format(time.RFC3339Nano)))
				return nil
			}
		}
	case reflect.Bool:
		switch v := raw.(type) {
		case string:
			parsed, err := strconv.ParseBool(v)
			if err != nil {
				return err
			}
			field.SetBool(parsed)
		case int64:
			field.SetBool(v != 0)
		case int32:
			field.SetBool(v != 0)
		case int:
			field.SetBool(v != 0)
		case float64:
			field.SetBool(v != 0)
		default:
			return fmt.Errorf("cannot convert %T to %s", value, field.Type())
		}
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v, ok := raw.(string); ok {
			parsed, err := strconv.ParseInt(v, 10, field.Type().Bits())
			if err != nil {
				return err
			}
			field.SetInt(parsed)
			return nil
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v, ok := raw.(string); ok {
			parsed, err := strconv.ParseUint(v, 10, field.Type().Bits())
			if err != nil {
				return err
			}
			field.SetUint(parsed)
			return nil
		}
	case reflect.Float32, reflect.Float64:
		if v, ok := raw.(string); ok {
			parsed, err := strconv.ParseFloat(v, field.Type().Bits())
			if err != nil {
				return err
			}
			field.SetFloat(parsed)
			return nil
		}
	}
	return fmt.Errorf("cannot convert %T to %s", value, field.Type())
}
