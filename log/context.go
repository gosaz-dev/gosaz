package log

import "context"

type loggerContextKey struct{}

// WithLogger attaches logger to ctx so downstream handlers and recovery
// middleware can retrieve the configured zap logger.
func WithLogger(ctx context.Context, logger *Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if logger == nil {
		return ctx
	}
	return context.WithValue(ctx, loggerContextKey{}, logger)
}

// FromContext returns the logger attached to ctx, or nil if none is present.
func FromContext(ctx context.Context) *Logger {
	if ctx == nil {
		return nil
	}
	l, _ := ctx.Value(loggerContextKey{}).(*Logger)
	return l
}
