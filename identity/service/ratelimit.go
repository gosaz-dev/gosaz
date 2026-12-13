package service

import (
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const maxRateLimitBuckets = 10000

// slidingWindowLimiter tracks request timestamps per key within a rolling window
// using bounded memory.
type slidingWindowLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	buckets   map[string][]time.Time
	lastSweep time.Time
}

func newSlidingWindowLimiter(limit int, window time.Duration) *slidingWindowLimiter {
	if limit <= 0 || window <= 0 {
		return nil
	}
	return &slidingWindowLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string][]time.Time),
	}
}

// Allow checks all non-empty keys atomically. If any key has already reached
// the configured limit inside the sliding window, Allow returns false without
// recording a new hit. Otherwise it records now for each key and returns true.
func (l *slidingWindowLimiter) Allow(now time.Time, keys ...string) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)

	if len(l.buckets) >= maxRateLimitBuckets {
		sweepInterval := l.window / 4
		if sweepInterval < time.Second {
			sweepInterval = time.Second
		}
		if l.lastSweep.IsZero() || now.Sub(l.lastSweep) >= sweepInterval {
			for k, times := range l.buckets {
				kept := pruneTimes(times, cutoff)
				if len(kept) == 0 {
					delete(l.buckets, k)
				} else {
					l.buckets[k] = kept
				}
			}
			l.lastSweep = now
		}
	}

	validKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		if k == "" {
			continue
		}
		kept := pruneTimes(l.buckets[k], cutoff)
		if len(kept) == 0 {
			delete(l.buckets, k)
		} else {
			l.buckets[k] = kept
		}
		if len(kept) >= l.limit {
			return false
		}
		validKeys = append(validKeys, k)
	}

	// Enforce hard memory bound even under cardinality floods of distinct keys.
	for _, k := range validKeys {
		if _, exists := l.buckets[k]; !exists && len(l.buckets) >= maxRateLimitBuckets {
			evictOldestBucket(l.buckets)
		}
		l.buckets[k] = append(l.buckets[k], now)
	}
	return true
}

func evictOldestBucket(buckets map[string][]time.Time) {
	var oldestKey string
	var oldestTime time.Time
	first := true
	for k, times := range buckets {
		var latest time.Time
		if len(times) > 0 {
			latest = times[len(times)-1]
		}
		if first || latest.Before(oldestTime) {
			oldestKey = k
			oldestTime = latest
			first = false
		}
	}
	if oldestKey != "" {
		delete(buckets, oldestKey)
	}
}

func pruneTimes(times []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(times) && !times[idx].After(cutoff) {
		idx++
	}
	if idx == 0 {
		return times
	}
	if idx >= len(times) {
		return nil
	}
	out := make([]time.Time, len(times)-idx)
	copy(out, times[idx:])
	return out
}

func normalizeClientIP(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(addr); err == nil && host != "" {
		addr = host
	}
	addr = strings.TrimPrefix(strings.TrimSuffix(addr, "]"), "[")
	if parsed, err := netip.ParseAddr(addr); err == nil {
		return parsed.Unmap().String()
	}
	return addr
}
