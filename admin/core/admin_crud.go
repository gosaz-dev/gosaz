package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	apicore "github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/internal/customfields"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	validation "github.com/gosaz-dev/gosaz/validate"
)

// SaveModel saves a model instance
func (a *Admin[T]) SaveModel(ctx context.Context, instance *T, isNew bool) error {
	// Apply save hooks if provided
	if a.config.SaveModel != nil {
		return a.config.SaveModel(ctx, a, instance, isNew)
	}

	// Default save behavior
	if isNew {
		return a.manager.Create(ctx, instance)
	}
	return a.manager.Update(ctx, instance)
}

// DeleteModel deletes a model instance
func (a *Admin[T]) DeleteModel(ctx context.Context, instance *T) error {
	// Apply delete hooks if provided
	if a.config.DeleteModel != nil {
		return a.config.DeleteModel(ctx, a, instance)
	}

	// Default delete behavior
	return a.manager.Delete(ctx, instance)
}

func (a *Admin[T]) GetObject(ctx context.Context, id interface{}) (interface{}, error) {
	intID, err := toInt64(id)
	if err != nil {
		return nil, err
	}

	instance, err := a.safeGetObjectByID(ctx, intID)
	if err != nil {
		return nil, err
	}
	return instance, nil
}

// validateData checks incoming mutation data against the schema field
// definitions. With partial=false (create) missing required fields are
// rejected; with partial=true (PATCH) only provided fields are checked.
func (a *Admin[T]) validateData(data map[string]interface{}, partial bool) error {
	if a.schema == nil {
		return nil
	}
	fv := validation.NewFieldValidator(validation.NewValidator())
	errs := &validation.ValidationErrors{}
	for _, field := range schema.FieldsOf(a.schema) {
		value, present := data[field.Name]
		if !present {
			// A create that omits a field with a Default gets the default.
			if !partial && field.Required && field.Default == nil {
				errs.Add(field.Name, "is required")
			}
			continue
		}
		if err := fv.ValidateField(field, value); err != nil {
			errs.Add(field.Name, err.Error())
		}
	}
	if errs.HasErrors() {
		return errs
	}
	return nil
}

func (a *Admin[T]) CreateObject(ctx context.Context, data map[string]interface{}) (interface{}, error) {
	if database := a.manager.Database(); database != nil {
		var result interface{}
		err := database.WithTx(ctx, func(tx *db.Tx) error {
			bound := *a
			bound.manager = a.manager.WithTx(tx)
			var err error
			result, err = bound.createObject(ctx, tx, data)
			return err
		})
		if err != nil {
			return nil, err
		}
		return result, nil
	}
	return a.createObject(ctx, nil, data)
}

func (a *Admin[T]) createObject(ctx context.Context, tx *db.Tx, data map[string]interface{}) (interface{}, error) {
	filtered, err := a.filterWritable(ctx, nil, true, data)
	if err != nil {
		return nil, err
	}

	// Full validation: missing required fields are rejected.
	if err := a.validateData(filtered, false); err != nil {
		return nil, err
	}

	// Create new instance. Schema defaults are applied first, as
	// Manager.New does, so a field the request omits gets its Default
	// (matching the public REST API) while an explicit value, including a
	// zero value such as false, still wins when the request data is decoded.
	var instance T
	if _, ok := any(&instance).(schema.Schema); ok {
		if err := orm.ApplyDefaults(&instance); err != nil {
			return nil, err
		}
	}

	// Custom fields go through their codec; the rest is decoded generically.
	generic, err := customfields.DecodeInto(&instance, filtered)
	if err != nil {
		return nil, fmt.Errorf("failed to decode data: %w", err)
	}
	if err := a.decodeSchemaFields(generic, &instance); err != nil {
		return nil, fmt.Errorf("failed to decode data: %w", err)
	}

	if err := a.SaveModel(ctx, &instance, true); err != nil {
		return nil, err
	}

	// A field left to a database-function default (gen_random_uuid(), now())
	// is filled by the database, so reload the row to show its value.
	created := &instance
	if a.hasDatabaseFunctionDefault() {
		if id, idErr := toInt64(a.getObjectID(created)); idErr == nil {
			if reloaded, getErr := a.safeGetObjectByID(ctx, id); getErr == nil && reloaded != nil {
				created = reloaded
			}
		}
	}

	user, _ := apicore.UserFromContext(ctx)
	objID := a.getObjectID(created)
	repr := a.getObjectLabel(created)
	changesJSON, _ := json.Marshal(filtered)
	if err := a.writeHistoryWithTx(ctx, tx, user, fmt.Sprintf("%v", objID), repr, ActionAdd, string(changesJSON)); err != nil {
		return nil, err
	}

	return created, nil
}

func (a *Admin[T]) UpdateObject(ctx context.Context, id interface{}, data map[string]interface{}) (interface{}, error) {
	if database := a.manager.Database(); database != nil {
		var result interface{}
		err := database.WithTx(ctx, func(tx *db.Tx) error {
			bound := *a
			bound.manager = a.manager.WithTx(tx)
			var err error
			result, err = bound.updateObject(ctx, tx, id, data)
			return err
		})
		if err != nil {
			return nil, err
		}
		return result, nil
	}
	return a.updateObject(ctx, nil, id, data)
}

func (a *Admin[T]) updateObject(ctx context.Context, tx *db.Tx, id interface{}, data map[string]interface{}) (interface{}, error) {
	intID, err := toInt64(id)
	if err != nil {
		return nil, err
	}

	// Ensure object exists (and permission hooks receive a concrete object path).
	instance, err := a.safeGetObjectByID(ctx, intID)
	if err != nil {
		return nil, err
	}

	filtered, err := a.filterWritable(ctx, instance, false, data)
	if err != nil {
		return nil, err
	}

	// Partial validation: provided fields must be valid, but omitted
	// required fields are fine (PATCH semantics).
	if err := a.validateData(filtered, true); err != nil {
		return nil, err
	}

	// PATCH semantics: only update provided fields and avoid writing zero-values
	// for fields omitted from request payload.
	updates := orm.UpdateMap{}
	for key, value := range filtered {
		if strings.EqualFold(key, "id") {
			continue
		}
		updates[key] = value
	}
	if len(updates) == 0 {
		return instance, nil
	}
	if a.config.SaveModel != nil {
		merged := *instance
		generic, err := customfields.DecodeInto(&merged, updates)
		if err != nil {
			return nil, fmt.Errorf("failed to decode data: %w", err)
		}
		if err := a.decodeSchemaFields(generic, &merged); err != nil {
			return nil, fmt.Errorf("failed to decode data: %w", err)
		}
		if err := a.config.SaveModel(ctx, a, &merged, false); err != nil {
			return nil, err
		}
	} else {
		decoded, err := customfields.GoValues(instance, updates)
		if err != nil {
			return nil, err
		}
		decoded, err = a.prepareJSONUpdateValues(instance, decoded)
		if err != nil {
			return nil, fmt.Errorf("failed to decode data: %w", err)
		}
		if err := a.manager.UpdateFields(ctx, intID, decoded); err != nil {
			return nil, err
		}
	}

	updated, err := a.safeGetObjectByID(ctx, intID)
	if err != nil {
		return nil, err
	}

	user, _ := apicore.UserFromContext(ctx)
	repr := a.getObjectLabel(updated)
	changesJSON := a.buildChangeDiffJSON(instance, updated, updates)
	if err := a.writeHistoryWithTx(ctx, tx, user, fmt.Sprintf("%v", intID), repr, ActionChange, changesJSON); err != nil {
		return nil, err
	}

	return updated, nil
}

type historyFieldDiff struct {
	Old interface{} `json:"old"`
	New interface{} `json:"new"`
}

func (a *Admin[T]) buildChangeDiffJSON(before, after *T, updates orm.UpdateMap) string {
	if len(updates) == 0 {
		return "{}"
	}

	hiddenSet := make(map[string]bool)
	for _, name := range schema.NonSerializableFieldNames(new(T)) {
		hiddenSet[name] = true
	}

	schemaFields := make(map[string]schema.Field)
	if a.schema != nil {
		for _, field := range schema.FieldsOf(a.schema) {
			schemaFields[field.Name] = field
		}
	}

	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	diff := make(map[string]historyFieldDiff)
	for _, key := range keys {
		if hiddenSet[key] {
			continue
		}

		var oldVal, newVal interface{}
		var foundOld, foundNew bool

		if field, ok := schemaFields[key]; ok {
			if resolved, resolvedOK := schema.ResolveField(before, field); resolvedOK {
				isHidden := false
				for _, alias := range resolved.Names() {
					if hiddenSet[alias] {
						isHidden = true
						break
					}
				}
				if isHidden {
					continue
				}
				oldVal, foundOld = fieldValueByIndex(before, resolved.StructField.Index)
				newVal, foundNew = fieldValueByIndex(after, resolved.StructField.Index)
				if field.Type == schema.TypeJSON {
					oldVal = normalizeJSONHistoryValue(oldVal)
					newVal = normalizeJSONHistoryValue(newVal)
				}
			}
		}

		if !foundOld {
			oldVal, foundOld = fieldValueByName(before, key)
		}
		if !foundNew {
			newVal, foundNew = fieldValueByName(after, key)
		}
		if !foundNew {
			newVal = updates[key]
		}

		if foundOld && historyValuesEqual(oldVal, newVal) {
			continue
		}

		diff[key] = historyFieldDiff{
			Old: oldVal,
			New: newVal,
		}
	}

	raw, err := json.Marshal(diff)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func fieldValueByIndex(obj interface{}, index []int) (interface{}, bool) {
	if obj == nil || len(index) == 0 {
		return nil, false
	}
	v := reflect.ValueOf(obj)
	for _, idx := range index {
		for v.Kind() == reflect.Ptr {
			if v.IsNil() {
				return nil, false
			}
			v = v.Elem()
		}
		if v.Kind() != reflect.Struct || idx < 0 || idx >= v.NumField() {
			return nil, false
		}
		v = v.Field(idx)
	}
	if !v.IsValid() || !v.CanInterface() {
		return nil, false
	}
	return v.Interface(), true
}

func fieldValueByName(obj interface{}, key string) (interface{}, bool) {
	if obj == nil || key == "" {
		return nil, false
	}
	v := reflect.ValueOf(obj)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil, false
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		if sf.Anonymous {
			if nested, ok := fieldValueByName(v.Field(i).Interface(), key); ok {
				return nested, true
			}
			continue
		}
		jsonName, _, _ := strings.Cut(sf.Tag.Get("json"), ",")
		dbName, _, _ := strings.Cut(sf.Tag.Get("db"), ",")
		for _, candidate := range []string{sf.Name, jsonName, dbName} {
			if candidate != "" && candidate != "-" && strings.EqualFold(candidate, key) {
				return v.Field(i).Interface(), true
			}
		}
	}
	return nil, false
}

func historyValuesEqual(a, b interface{}) bool {
	if a == nil && b == nil {
		return true
	}
	if ta, ok := asTime(a); ok {
		if tb, ok := asTime(b); ok {
			return ta.Equal(tb)
		}
		return false
	}
	if reflect.DeepEqual(a, b) {
		return true
	}
	aj, aErr := json.Marshal(a)
	bj, bErr := json.Marshal(b)
	if aErr == nil && bErr == nil {
		return bytes.Equal(aj, bj)
	}
	return false
}

func asTime(v interface{}) (time.Time, bool) {
	switch tv := v.(type) {
	case time.Time:
		return tv, true
	case *time.Time:
		if tv == nil {
			return time.Time{}, false
		}
		return *tv, true
	default:
		return time.Time{}, false
	}
}

func (a *Admin[T]) DeleteObject(ctx context.Context, id interface{}) error {
	if database := a.manager.Database(); database != nil {
		return database.WithTx(ctx, func(tx *db.Tx) error {
			bound := *a
			bound.manager = a.manager.WithTx(tx)
			return bound.deleteObject(ctx, tx, id)
		})
	}
	return a.deleteObject(ctx, nil, id)
}

func (a *Admin[T]) deleteObject(ctx context.Context, tx *db.Tx, id interface{}) error {
	intID, err := toInt64(id)
	if err != nil {
		return err
	}

	instance, err := a.safeGetObjectByID(ctx, intID)
	if err != nil {
		return err
	}
	repr := a.getObjectLabel(instance)
	if err := a.DeleteModel(ctx, instance); err != nil {
		return err
	}

	user, _ := apicore.UserFromContext(ctx)
	if err := a.writeHistoryWithTx(ctx, tx, user, fmt.Sprintf("%v", intID), repr, ActionDelete, ""); err != nil {
		return err
	}

	return nil
}

func (a *Admin[T]) safeGetObjectByID(ctx context.Context, id int64) (*T, error) {
	// Primary path: direct lookup by manager.
	// Some model/config combinations can panic inside typed filter resolution.
	var recovered any
	var getErr error
	var obj *T
	func() {
		defer func() {
			if r := recover(); r != nil {
				recovered = r
			}
		}()
		obj, getErr = a.manager.Get(ctx, id)
	}()
	if recovered == nil && getErr == nil && obj != nil {
		return obj, nil
	}

	// Fallback path: scan all records and match by extracted ID.
	// This is slower but keeps admin operations working while ORM lookup
	// expression typing is being hardened.
	all, listErr := a.manager.All(ctx)
	if listErr != nil {
		if getErr != nil {
			return nil, getErr
		}
		if recovered != nil {
			return nil, fmt.Errorf("failed to get object with id %d: recovered panic %v", id, recovered)
		}
		return nil, listErr
	}
	for _, candidate := range all {
		candidateID := a.getObjectID(candidate)
		parsedID, parseErr := toInt64(candidateID)
		if parseErr != nil {
			continue
		}
		if parsedID == id {
			return candidate, nil
		}
	}

	if getErr != nil {
		return nil, getErr
	}
	if recovered != nil {
		return nil, fmt.Errorf("object with id %d not found after recovered panic: %v", id, recovered)
	}
	return nil, fmt.Errorf("object with id %d not found", id)
}

func newMapstructureDecoder(result interface{}) (*mapstructure.Decoder, error) {
	config := &mapstructure.DecoderConfig{
		Metadata:         nil,
		Result:           result,
		TagName:          "json",
		WeaklyTypedInput: true,
		Squash:           true,
		// The instance already holds the schema defaults: an explicit null
		// must clear a field and a sent list or map must replace the
		// default, not merge into it.
		ZeroFields: true,
		DecodeHook: mapstructure.ComposeDecodeHookFunc(
			stringToDateTimeHook(),
		),
	}

	return mapstructure.NewDecoder(config)
}

// decodeData uses mapstructure to decode a map into the model struct
func (a *Admin[T]) decodeData(data map[string]interface{}, result interface{}) error {
	decoder, err := newMapstructureDecoder(result)
	if err != nil {
		return err
	}

	return decoder.Decode(data)
}

// decodeSchemaFields decodes submitted values into instance by resolving each
// key through the model's schema definition rather than struct json tags.
func (a *Admin[T]) decodeSchemaFields(data map[string]interface{}, instance *T) error {
	if a.schema == nil {
		return a.decodeData(data, instance)
	}
	if len(data) == 0 {
		return nil
	}

	fields := schema.FieldsOf(a.schema)
	schemaFields := make(map[string]schema.Field, len(fields))
	for _, field := range fields {
		schemaFields[field.Name] = field
	}

	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	elem := reflect.ValueOf(instance).Elem()
	for _, key := range keys {
		field, ok := schemaFields[key]
		if !ok {
			return fmt.Errorf("admin: field %q has no matching struct field on %T", key, *instance)
		}
		resolved, ok := schema.ResolveField(instance, field)
		if !ok {
			return fmt.Errorf("admin: field %q has no matching struct field on %T", key, *instance)
		}
		dst, err := elem.FieldByIndexErr(resolved.StructField.Index)
		if err != nil {
			return fmt.Errorf("field %q: %w", key, err)
		}

		val := data[key]
		if val == nil {
			dst.Set(reflect.Zero(dst.Type()))
			continue
		}

		if field.Type == schema.TypeJSON {
			if err := setAdminJSONField(dst, val); err != nil {
				return fmt.Errorf("field %q: %w", key, err)
			}
			continue
		}

		decoder, err := newMapstructureDecoder(dst.Addr().Interface())
		if err != nil {
			return fmt.Errorf("field %q: %w", key, err)
		}
		if err := decoder.Decode(val); err != nil {
			return fmt.Errorf("field %q: %w", key, err)
		}
	}

	return nil
}

func encodeAdminJSONBytes(val interface{}) ([]byte, error) {
	switch v := val.(type) {
	case schema.JSON:
		trimmed := bytes.TrimSpace(v)
		if len(trimmed) == 0 {
			return nil, nil
		}
		if !json.Valid(trimmed) {
			return nil, fmt.Errorf("invalid JSON value")
		}
		return append([]byte(nil), v...), nil
	case *schema.JSON:
		if v == nil {
			return nil, nil
		}
		return encodeAdminJSONBytes(*v)
	case json.RawMessage:
		trimmed := bytes.TrimSpace(v)
		if len(trimmed) == 0 {
			return nil, nil
		}
		if !json.Valid(trimmed) {
			return nil, fmt.Errorf("invalid JSON value")
		}
		return append([]byte(nil), v...), nil
	case []byte:
		trimmed := bytes.TrimSpace(v)
		if len(trimmed) == 0 {
			return nil, nil
		}
		if !json.Valid(trimmed) {
			return nil, fmt.Errorf("invalid JSON value")
		}
		return append([]byte(nil), v...), nil
	default:
		encoded, err := json.Marshal(val)
		if err != nil {
			return nil, fmt.Errorf("invalid JSON value: %w", err)
		}
		return encoded, nil
	}
}

func setAdminJSONField(dst reflect.Value, val interface{}) error {
	encoded, err := encodeAdminJSONBytes(val)
	if err != nil {
		return err
	}
	if dst.Kind() == reflect.Slice && dst.Type().Elem().Kind() == reflect.Uint8 {
		if encoded == nil {
			dst.Set(reflect.Zero(dst.Type()))
		} else {
			dst.SetBytes(encoded)
		}
		return nil
	}
	if dst.Kind() == reflect.Ptr && dst.Type().Elem().Kind() == reflect.Slice && dst.Type().Elem().Elem().Kind() == reflect.Uint8 {
		if encoded == nil {
			dst.Set(reflect.Zero(dst.Type()))
			return nil
		}
		ptr := reflect.New(dst.Type().Elem())
		ptr.Elem().SetBytes(encoded)
		dst.Set(ptr)
		return nil
	}
	if encoded == nil {
		dst.Set(reflect.Zero(dst.Type()))
		return nil
	}
	decoded := reflect.New(dst.Type())
	if err := json.Unmarshal(encoded, decoded.Interface()); err != nil {
		return fmt.Errorf("invalid JSON value for %s: %w", dst.Type(), err)
	}
	dst.Set(decoded.Elem())
	return nil
}

func (a *Admin[T]) prepareJSONUpdateValues(instance *T, updates map[string]interface{}) (map[string]interface{}, error) {
	if a.schema == nil || len(updates) == 0 {
		return updates, nil
	}
	fields := schema.FieldsOf(a.schema)
	jsonFields := make(map[string]schema.Field)
	for _, field := range fields {
		if field.Type == schema.TypeJSON {
			jsonFields[field.Name] = field
		}
	}
	if len(jsonFields) == 0 {
		return updates, nil
	}

	result := make(map[string]interface{}, len(updates))
	for key, value := range updates {
		field, isJSON := jsonFields[key]
		if !isJSON || value == nil {
			result[key] = value
			continue
		}
		resolved, ok := schema.ResolveField(instance, field)
		if !ok {
			encoded, err := encodeAdminJSONBytes(value)
			if err != nil {
				return nil, fmt.Errorf("field %q: %w", key, err)
			}
			result[key] = schema.JSON(encoded)
			continue
		}
		dst := reflect.New(resolved.StructField.Type).Elem()
		if err := setAdminJSONField(dst, value); err != nil {
			return nil, fmt.Errorf("field %q: %w", key, err)
		}
		result[key] = dst.Interface()
	}
	return result, nil
}

func normalizeJSONHistoryValue(val interface{}) interface{} {
	switch raw := val.(type) {
	case []byte:
		if len(bytes.TrimSpace(raw)) == 0 {
			return nil
		}
		if json.Valid(raw) {
			return json.RawMessage(raw)
		}
		return raw
	case schema.JSON:
		if len(bytes.TrimSpace(raw)) == 0 {
			return nil
		}
		return raw
	default:
		return val
	}
}

// stringToDateTimeHook handles conversion from string (ISO8601 or similar) to time.Time
func stringToDateTimeHook() mapstructure.DecodeHookFunc {
	return func(
		f reflect.Type,
		t reflect.Type,
		data interface{}) (interface{}, error) {
		if f.Kind() != reflect.String {
			return data, nil
		}
		if t != reflect.TypeOf(time.Time{}) {
			return data, nil
		}

		str := data.(string)
		if str == "" {
			return time.Time{}, nil
		}

		// Try multiple formats
		formats := []string{
			time.RFC3339,
			"2006-01-02T15:04",
			"2006-01-02",
		}

		for _, format := range formats {
			if b, err := time.Parse(format, str); err == nil {
				return b, nil
			}
		}

		return data, nil
	}
}

// getObjectID returns the primary key value of an object
func (a *Admin[T]) getObjectID(obj *T) interface{} {
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	// Try common ID fields
	for _, name := range []string{"ID", "Id", "id"} {
		f := val.FieldByName(name)
		if f.IsValid() {
			return f.Interface()
		}
	}

	return nil
}

// getObjectLabel returns a descriptive label for an object
func (a *Admin[T]) getObjectLabel(obj *T) string {
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	hidden := make(map[string]bool)
	for _, name := range schema.NonSerializableFieldNames(new(T)) {
		hidden[strings.ToLower(name)] = true
	}

	// 1. Try common label fields
	for _, name := range []string{"Name", "Title", "Label", "Email", "Username", "DisplayName", "Subject", "Description", "Code", "Slug"} {
		if hidden[strings.ToLower(name)] {
			continue
		}
		f := val.FieldByName(name)
		if f.IsValid() {
			str := fmt.Sprintf("%v", f.Interface())
			if len(str) > 100 {
				return str[:97] + "..."
			}
			return str
		}
	}

	// 2. Try ID
	modelLabel := a.name
	if a.metadata != nil && a.metadata.VerboseName != "" {
		modelLabel = a.metadata.VerboseName
	} else if a.config != nil && a.config.VerboseName != "" {
		modelLabel = a.config.VerboseName
	}

	id := a.getObjectID(obj)
	if id != nil {
		return fmt.Sprintf("%s #%v", modelLabel, id)
	}

	return modelLabel
}

// toInt64 converts interface{} to int64
func toInt64(v interface{}) (int64, error) {
	if v == nil {
		return 0, fmt.Errorf("id is nil")
	}

	// Handle standard types
	switch val := v.(type) {
	case int:
		return int64(val), nil
	case int8:
		return int64(val), nil
	case int16:
		return int64(val), nil
	case int32:
		return int64(val), nil
	case int64:
		return val, nil
	case uint:
		if uint64(val) > math.MaxInt64 {
			return 0, fmt.Errorf("uint value %d exceeds max int64", val)
		}
		return int64(val), nil
	case uint8:
		return int64(val), nil
	case uint16:
		return int64(val), nil
	case uint32:
		return int64(val), nil
	case uint64:
		if val > math.MaxInt64 {
			return 0, fmt.Errorf("uint64 value %d exceeds max int64", val)
		}
		return int64(val), nil
	case float32:
		return int64(val), nil
	case float64:
		return int64(val), nil // Care needed for precision loss
	case string:
		// Attempt parsing
		var i int64
		if _, err := fmt.Sscanf(val, "%d", &i); err == nil {
			return i, nil
		}
		return 0, fmt.Errorf("cannot parse string %q as int64", val)
	}

	// Fallback to absolute strict reflection (unlikely needed with above switch)
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u := rv.Uint()
		if u > math.MaxInt64 {
			return 0, fmt.Errorf("uint value %d exceeds max int64", u)
		}
		return int64(u), nil
	case reflect.Float32, reflect.Float64:
		return int64(rv.Float()), nil
	}

	return 0, fmt.Errorf("cannot convert %T to int64", v)
}

// hasDatabaseFunctionDefault reports whether a field's Default names a
// database function, which the database, not Go, evaluates on insert.
func (a *Admin[T]) hasDatabaseFunctionDefault() bool {
	if a.schema == nil {
		return false
	}
	for _, field := range schema.FieldsOf(a.schema) {
		if schema.IsDatabaseFunctionDefault(field.Default) {
			return true
		}
	}
	return false
}
