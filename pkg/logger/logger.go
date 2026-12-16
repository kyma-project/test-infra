package logger

import "context"

// Logger is the structured logging interface implemented by every logger in this package.
// Leveled methods follow go.uber.org/zap.SugaredLogger semantics.
type Logger interface {
	Debug(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Error(args ...interface{})

	Debugf(template string, args ...interface{})
	Infof(template string, args ...interface{})
	Warnf(template string, args ...interface{})
	Errorf(template string, args ...interface{})

	Debugw(msg string, keysAndValues ...interface{})
	Infow(msg string, keysAndValues ...interface{})
	Warnw(msg string, keysAndValues ...interface{})
	Errorw(msg string, keysAndValues ...interface{})

	// With creates a child logger with additional context fields.
	With(args ...interface{}) Logger

	// WithSpanContext creates a child logger enriched with GCP Cloud Logging
	// trace correlation fields extracted from the span context in ctx.
	WithSpanContext(ctx context.Context, projectID string) (Logger, error)

	// Sync flushes any buffered log entries.
	Sync() error
}
