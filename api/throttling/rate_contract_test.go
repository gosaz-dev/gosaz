package throttling

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateRate_ValidRates(t *testing.T) {
	for _, rate := range []string{"100/min", "1/sec", "5/hour", "10/day"} {
		t.Run(rate, func(t *testing.T) {
			require.NoError(t, ValidateRate(rate))
		})
	}
}

func TestValidateRate_InvalidRates(t *testing.T) {
	for _, rate := range []string{"10/fortnight", "abc/min", "0/min", "-1/min", "100", ""} {
		t.Run(strconv.Quote(rate), func(t *testing.T) {
			err := ValidateRate(rate)
			require.Error(t, err)
			assert.Contains(t, err.Error(), rate)
			assert.Contains(t, err.Error(), strconv.Quote(rate))
		})
	}
}

func TestRateThrottleConstructors_PanicOnInvalidRate(t *testing.T) {
	cases := []struct {
		name string
		call func()
	}{
		{
			name: "NewAnonRateThrottle",
			call: func() { _ = NewAnonRateThrottle("10/fortnight") },
		},
		{
			name: "NewAnonRateThrottleWithStore",
			call: func() { _ = NewAnonRateThrottleWithStore("10/fortnight", nil) },
		},
		{
			name: "NewUserRateThrottle",
			call: func() { _ = NewUserRateThrottle("10/fortnight") },
		},
		{
			name: "NewUserRateThrottleWithStore",
			call: func() { _ = NewUserRateThrottleWithStore("10/fortnight", nil) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var recovered any
			func() {
				defer func() {
					recovered = recover()
				}()
				tc.call()
			}()
			require.NotNil(t, recovered, "%s must panic on an invalid rate", tc.name)
			msg := fmt.Sprint(recovered)
			assert.Contains(t, msg, "throttling: ")
			assert.Contains(t, msg, "10/fortnight")
		})
	}
}
