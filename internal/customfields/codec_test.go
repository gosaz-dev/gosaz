package customfields

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scalar stores any driver value and accepts it back only with the same Go
// type, so a round trip proves the decoder hands Scan the encoder's kind.
type scalar struct{ v any }

func (s scalar) Value() (driver.Value, error) { return s.v, nil }

func (s *scalar) Scan(src any) error {
	if src == nil {
		s.v = nil
		return nil
	}
	s.v = src
	return nil
}

type strictTime struct{ t time.Time }

func (s strictTime) Value() (driver.Value, error) { return s.t, nil }

func (s *strictTime) Scan(src any) error {
	t, ok := src.(time.Time)
	if !ok {
		return errors.New("strictTime scans only time.Time")
	}
	s.t = t
	return nil
}

type strictFloat struct{ f float64 }

func (s strictFloat) Value() (driver.Value, error) { return s.f, nil }

func (s *strictFloat) Scan(src any) error {
	f, ok := src.(float64)
	if !ok {
		return errors.New("strictFloat scans only float64")
	}
	s.f = f
	return nil
}

// point controls its own JSON form as an object.
type point struct{ X, Y int }

func (p point) Value() (driver.Value, error) { return nil, nil }
func (p *point) Scan(any) error              { return nil }
func (p point) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]int{"x": p.X, "y": p.Y})
}

func (p *point) UnmarshalJSON(raw []byte) error {
	var decoded struct{ X, Y int }
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return err
	}
	*p = point(decoded)
	return nil
}

// roundTrip encodes field, sends it through encoding/json like an HTTP
// response and request would, and decodes it into a new value of the same type.
func roundTrip[T any](t *testing.T, value T) T {
	t.Helper()
	encoded, err := JSONValue(reflect.ValueOf(&value).Elem())
	require.NoError(t, err)
	wire, err := json.Marshal(encoded)
	require.NoError(t, err)
	var decoded any
	require.NoError(t, json.Unmarshal(wire, &decoded))

	var out T
	require.NoError(t, SetJSONValue(reflect.ValueOf(&out).Elem(), decoded))
	return out
}

func TestScannerFallbackRoundTripsEveryDriverKind(t *testing.T) {
	for name, value := range map[string]any{
		"string": "hello",
		"bool":   true,
		"int64":  int64(42),
		"float":  2.5,
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, value, roundTrip(t, scalar{v: value}).v)
		})
	}
	t.Run("utf-8 bytes become a string", func(t *testing.T) {
		assert.Equal(t, "text", roundTrip(t, scalar{v: []byte("text")}).v)
	})
	t.Run("time", func(t *testing.T) {
		at := time.Date(2026, 12, 5, 10, 30, 0, 123456789, time.UTC)
		assert.True(t, at.Equal(roundTrip(t, strictTime{t: at}).t))
	})
	t.Run("integral float", func(t *testing.T) {
		assert.InDelta(t, 2.0, roundTrip(t, strictFloat{f: 2}).f, 0)
	})
}

func TestJSONValueRejectsBinaryBytes(t *testing.T) {
	_, err := JSONValue(reflect.ValueOf(scalar{v: []byte{0xff, 0xfe}}))
	require.ErrorContains(t, err, "json.Marshaler")
}

func TestUnmarshalerReceivesNonStringJSON(t *testing.T) {
	assert.Equal(t, point{X: 1, Y: 2}, roundTrip(t, point{X: 1, Y: 2}))

	var out *point
	require.NoError(t, SetJSONValue(reflect.ValueOf(&out).Elem(), map[string]any{"x": 3.0, "y": 4.0}))
	require.NotNil(t, out)
	assert.Equal(t, point{X: 3, Y: 4}, *out)
}

func TestSetJSONValueAssignsGoValuesDirectly(t *testing.T) {
	var value strictTime
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	require.NoError(t, SetJSONValue(reflect.ValueOf(&value).Elem(), strictTime{t: at}))
	assert.Equal(t, at, value.t)

	var optional *strictTime
	require.NoError(t, SetJSONValue(reflect.ValueOf(&optional).Elem(), strictTime{t: at}))
	require.NotNil(t, optional)
	assert.Equal(t, at, optional.t)
}

func TestSetJSONValueRejectsUnscannableJSON(t *testing.T) {
	var value scalar
	err := SetJSONValue(reflect.ValueOf(&value).Elem(), map[string]any{"a": 1.0})
	require.ErrorContains(t, err, "json.Unmarshaler")
}
