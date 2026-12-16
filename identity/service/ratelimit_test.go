package service

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSlidingWindowLimiterAllowWithRetry(t *testing.T) {
	limiter := newSlidingWindowLimiter(2, time.Minute)
	base := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	allowed, retry := limiter.AllowWithRetry(base, "ip:1.2.3.4", "user:alice")
	require.True(t, allowed)
	require.Zero(t, retry)

	allowed, retry = limiter.AllowWithRetry(base.Add(15*time.Second), "ip:1.2.3.4", "user:alice")
	require.True(t, allowed)
	require.Zero(t, retry)

	// Third attempt at +20s: oldest hit at base expires at base+60s -> 40s remaining.
	allowed, retry = limiter.AllowWithRetry(base.Add(20*time.Second), "ip:1.2.3.4", "user:alice")
	require.False(t, allowed)
	require.Equal(t, 40*time.Second, retry)

	// After oldest hit expires, another attempt is allowed.
	allowed, retry = limiter.AllowWithRetry(base.Add(61*time.Second), "ip:1.2.3.4", "user:alice")
	require.True(t, allowed)
	require.Zero(t, retry)
}

func TestSlidingWindowLimiterAllowWithRetryTakesMaxAcrossLimitedKeys(t *testing.T) {
	limiter := newSlidingWindowLimiter(1, time.Minute)
	base := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	// ip bucket hit at t=0 (expires at t=60s)
	allowed, _ := limiter.AllowWithRetry(base, "ip:1.2.3.4")
	require.True(t, allowed)

	// user bucket hit at t=25s (expires at t=85s)
	allowed, _ = limiter.AllowWithRetry(base.Add(25*time.Second), "user:bob")
	require.True(t, allowed)

	// Checking both at t=30s: ip needs 30s, user needs 55s -> max is 55s.
	allowed, retry := limiter.AllowWithRetry(base.Add(30*time.Second), "ip:1.2.3.4", "user:bob")
	require.False(t, allowed)
	require.Equal(t, 55*time.Second, retry)
}

func TestRateLimitErrorWrapsErrRateLimited(t *testing.T) {
	err := &RateLimitError{RetryAfter: 42 * time.Second}
	require.True(t, errors.Is(err, ErrRateLimited))
	var rl *RateLimitError
	require.True(t, errors.As(err, &rl))
	require.Equal(t, 42*time.Second, rl.RetryAfter)
}
