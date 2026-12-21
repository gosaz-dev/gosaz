package schema

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
)

// JSON stores raw JSON bytes for schema.JSONField columns.
//
// Unlike plain []byte (which encoding/json base64-encodes), JSON marshals and
// unmarshals directly as structured JSON and implements sql.Scanner and
// driver.Valuer for both PostgreSQL JSONB/JSON and SQLite TEXT columns.
type JSON []byte

// NewJSON marshals v into a JSON value.
func NewJSON(v any) (JSON, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("schema.NewJSON: %w", err)
	}
	return JSON(raw), nil
}

// MarshalJSON emits the raw JSON value, or JSON null when empty.
func (j JSON) MarshalJSON() ([]byte, error) {
	trimmed := bytes.TrimSpace(j)
	if len(trimmed) == 0 {
		return []byte("null"), nil
	}
	if !json.Valid(trimmed) {
		return nil, errors.New("schema.JSON: invalid JSON")
	}
	return j, nil
}

// UnmarshalJSON copies valid JSON bytes into j.
func (j *JSON) UnmarshalJSON(data []byte) error {
	if j == nil {
		return errors.New("schema.JSON: UnmarshalJSON on nil pointer")
	}
	if !json.Valid(data) {
		return errors.New("schema.JSON: invalid JSON")
	}
	*j = append((*j)[0:0], data...)
	return nil
}

// Scan implements sql.Scanner for database drivers returning nil, []byte, or string.
func (j *JSON) Scan(src any) error {
	if j == nil {
		return errors.New("schema.JSON: Scan on nil pointer")
	}
	switch v := src.(type) {
	case nil:
		*j = nil
		return nil
	case []byte:
		if v == nil {
			*j = nil
			return nil
		}
		cp := make(JSON, len(v))
		copy(cp, v)
		*j = cp
		return nil
	case string:
		*j = JSON(v)
		return nil
	default:
		return fmt.Errorf("schema.JSON: cannot scan %T", src)
	}
}

// Value implements driver.Valuer. Empty or whitespace-only values store SQL NULL;
// non-empty values must be valid JSON and are returned as a string so both
// PostgreSQL JSONB/JSON and SQLite TEXT columns store text/JSON rather than BLOB.
func (j JSON) Value() (driver.Value, error) {
	trimmed := bytes.TrimSpace(j)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if !json.Valid(trimmed) {
		return nil, errors.New("schema.JSON: invalid JSON")
	}
	return string(j), nil
}

// Bytes returns the underlying JSON bytes.
func (j JSON) Bytes() []byte {
	return []byte(j)
}

// String returns the JSON value as a string.
func (j JSON) String() string {
	return string(j)
}

// Valid reports whether j contains syntactically valid JSON.
func (j JSON) Valid() bool {
	return json.Valid(j)
}

// IsNull reports whether j is empty, whitespace-only, or JSON null.
func (j JSON) IsNull() bool {
	trimmed := bytes.TrimSpace(j)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

// Unmarshal decodes the stored JSON into dst.
func (j JSON) Unmarshal(dst any) error {
	return json.Unmarshal(j, dst)
}
