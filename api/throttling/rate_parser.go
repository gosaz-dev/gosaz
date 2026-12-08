package throttling

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ValidateRate checks whether rate is a valid throttle rate string such as
// "100/min" or "1000/day". Use it to check rates that come from configuration
// before passing them to NewAnonRateThrottle or NewUserRateThrottle.
func ValidateRate(rate string) error {
	_, _, err := parseRate(rate)
	return err
}

// parseRate parses a rate string like "100/hour" or "1000/day"
// Returns (limit, duration, error)
func parseRate(rate string) (int, time.Duration, error) {
	parts := strings.Split(rate, "/")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid throttle rate %q: expected <limit>/<period> (e.g. \"100/min\")", rate)
	}

	limit, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || limit <= 0 {
		return 0, 0, fmt.Errorf("invalid limit %q in rate %q: must be a positive integer", parts[0], rate)
	}

	period := strings.TrimSpace(strings.ToLower(parts[1]))
	var duration time.Duration

	switch {
	case strings.HasPrefix(period, "sec"):
		duration = time.Second
	case strings.HasPrefix(period, "min"):
		duration = time.Minute
	case strings.HasPrefix(period, "hour") || strings.HasPrefix(period, "hr"):
		duration = time.Hour
	case strings.HasPrefix(period, "day"):
		duration = 24 * time.Hour
	default:
		return 0, 0, fmt.Errorf("invalid throttle rate %q: period must be sec, min, hour or day (e.g. \"100/min\")", rate)
	}

	return limit, duration, nil
}
