package errors

import (
	"context"
	"sync"

	gosazerrors "github.com/gosaz-dev/gosaz/errors"
)

type requestErrorSlotKey struct{}
type debugModeKey struct{}

type requestErrorSlot struct {
	mu  sync.Mutex
	err error
}

// WithErrorRecorder attaches a per-request error slot to ctx so handlers can
// report the underlying error of a 5xx response to the access-log middleware
// without emitting a duplicate log line.
func WithErrorRecorder(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Value(requestErrorSlotKey{}).(*requestErrorSlot); ok {
		return ctx
	}
	return context.WithValue(ctx, requestErrorSlotKey{}, &requestErrorSlot{})
}

// HasErrorRecorder reports whether ctx carries an active request error slot.
func HasErrorRecorder(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	_, ok := ctx.Value(requestErrorSlotKey{}).(*requestErrorSlot)
	return ok
}

// RecordRequestError attaches err (wrapped with a stack trace at the caller if
// not already present) to the request's error slot. The first recorded error
// wins so subsequent fallback writes cannot obscure the root cause.
func RecordRequestError(ctx context.Context, err error) {
	if ctx == nil || err == nil {
		return
	}
	slot, ok := ctx.Value(requestErrorSlotKey{}).(*requestErrorSlot)
	if !ok || slot == nil {
		return
	}
	wrapped := gosazerrors.WithStackSkip(err, 1)
	slot.mu.Lock()
	if slot.err == nil {
		slot.err = wrapped
	}
	slot.mu.Unlock()
}

// RecordedRequestError returns the error recorded for the request, if any.
func RecordedRequestError(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	slot, ok := ctx.Value(requestErrorSlotKey{}).(*requestErrorSlot)
	if !ok || slot == nil {
		return nil
	}
	slot.mu.Lock()
	err := slot.err
	slot.mu.Unlock()
	return err
}

// WithDebugMode stores whether the server is running with app.debug enabled.
func WithDebugMode(ctx context.Context, debug bool) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, debugModeKey{}, debug)
}

// IsDebugMode reports whether app.debug is enabled for the current request.
func IsDebugMode(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(debugModeKey{}).(bool)
	return v
}
