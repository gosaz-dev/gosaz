package schema

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	_ json.Marshaler   = JSON(nil)
	_ json.Unmarshaler = (*JSON)(nil)
	_ sql.Scanner      = (*JSON)(nil)
	_ driver.Valuer    = JSON(nil)
)

func TestJSONMarshalUnmarshal(t *testing.T) {
	type record struct {
		Attrs JSON `json:"attrs"`
		Opt   JSON `json:"opt,omitempty"`
	}

	raw, err := json.Marshal(record{
		Attrs: JSON(`{"warranty":"2 years","tags":["pro"]}`),
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"attrs":{"warranty":"2 years","tags":["pro"]}}`, string(raw))

	// Nil and empty marshal to null when not omitempty.
	raw, err = json.Marshal(record{})
	require.NoError(t, err)
	assert.JSONEq(t, `{"attrs":null}`, string(raw))

	raw, err = json.Marshal(record{Attrs: JSON("   ")})
	require.NoError(t, err)
	assert.JSONEq(t, `{"attrs":null}`, string(raw))

	// Invalid JSON fails loudly instead of silently base64-encoding.
	_, err = json.Marshal(record{Attrs: JSON("not-json{{{")})
	require.Error(t, err)

	// Unmarshal into struct copies bytes independently of input buffer.
	input := []byte(`{"attrs":{"count":3},"opt":[1,2]}`)
	var decoded record
	require.NoError(t, json.Unmarshal(input, &decoded))
	input[15] = '9' // Mutate original input buffer.
	assert.JSONEq(t, `{"count":3}`, decoded.Attrs.String())
	assert.JSONEq(t, `[1,2]`, decoded.Opt.String())

	// Direct UnmarshalJSON rejects invalid JSON and nil receiver.
	var j JSON
	require.Error(t, j.UnmarshalJSON([]byte("{invalid")))
	var nilPtr *JSON
	require.Error(t, nilPtr.UnmarshalJSON([]byte(`{}`)))

	// UnmarshalJSON with null stores "null".
	require.NoError(t, json.Unmarshal([]byte(`null`), &j))
	assert.Equal(t, JSON("null"), j)
	assert.True(t, j.IsNull())
}

func TestJSONScanAndValue(t *testing.T) {
	var j JSON

	// Scan nil -> nil.
	require.NoError(t, j.Scan(nil))
	assert.Nil(t, j)

	// Scan []byte copies the slice so driver buffer reuse cannot corrupt it.
	buf := []byte(`{"k":"v"}`)
	require.NoError(t, j.Scan(buf))
	buf[2] = 'X'
	assert.Equal(t, JSON(`{"k":"v"}`), j)

	// Scan nil []byte -> nil.
	var nilBytes []byte
	require.NoError(t, j.Scan(nilBytes))
	assert.Nil(t, j)

	// Scan string (SQLite TEXT).
	require.NoError(t, j.Scan(`[1,2,3]`))
	assert.Equal(t, JSON(`[1,2,3]`), j)

	// Scan unsupported type fails loudly.
	require.Error(t, j.Scan(12345))

	// Value returns nil for empty/whitespace, string for valid JSON, error for invalid.
	val, err := JSON(nil).Value()
	require.NoError(t, err)
	assert.Nil(t, val)

	val, err = JSON("  ").Value()
	require.NoError(t, err)
	assert.Nil(t, val)

	val, err = JSON(`{"ok":true}`).Value()
	require.NoError(t, err)
	assert.Equal(t, `{"ok":true}`, val)

	_, err = JSON("{bad").Value()
	require.Error(t, err)
}

func TestJSONHelpers(t *testing.T) {
	j, err := NewJSON(map[string]any{"a": 1})
	require.NoError(t, err)
	assert.True(t, j.Valid())
	assert.False(t, j.IsNull())
	assert.Equal(t, []byte(`{"a":1}`), j.Bytes())
	assert.Equal(t, `{"a":1}`, j.String())

	var out map[string]int
	require.NoError(t, j.Unmarshal(&out))
	assert.Equal(t, map[string]int{"a": 1}, out)

	assert.True(t, JSON(nil).IsNull())
	assert.True(t, JSON("null").IsNull())
	assert.True(t, JSON("  null  ").IsNull())
	assert.False(t, JSON("{}").IsNull())
	assert.False(t, JSON("invalid").Valid())

	_, err = NewJSON(make(chan int))
	require.Error(t, err)
}
