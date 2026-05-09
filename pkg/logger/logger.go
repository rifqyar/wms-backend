// Package logger provides a structured, context-aware logger built on uber-go/zap.
// It supports correlation ID, tenant ID, and trace ID propagation via context.
package logger

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// contextKey is an unexported type for context keys in this package.
type contextKey string

const loggerKey contextKey = "logger"

// Fields defines standard context field names.
const (
	FieldRequestID  = "request_id"
	FieldTenantID   = "tenant_id"
	FieldUserID     = "user_id"
	FieldTraceID    = "trace_id"
	FieldWarehouseID = "warehouse_id"
)

// New creates a production-ready zap logger.
// format: "json" or "console"
// level: "debug", "info", "warn", "error"
func New(level, format string) (*zap.Logger, error) {
	var zapLevel zapcore.Level
	if err := zapLevel.UnmarshalText([]byte(level)); err != nil {
		zapLevel = zapcore.InfoLevel
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(zapLevel)
	cfg.DisableCaller = false
	cfg.DisableStacktrace = false

	if format == "console" {
		cfg.Encoding = "console"
		cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		cfg.Encoding = "json"
	}

	return cfg.Build()
}

// WithContext returns a logger enriched with standard context fields
// (request_id, tenant_id, trace_id) extracted from the given context.
func WithContext(ctx context.Context, log *zap.Logger) *zap.Logger {
	if ctx == nil {
		return log
	}

	fields := make([]zap.Field, 0, 4)

	if v := ctx.Value(contextKey(FieldRequestID)); v != nil {
		fields = append(fields, zap.String(FieldRequestID, v.(string)))
	}
	if v := ctx.Value(contextKey(FieldTenantID)); v != nil {
		fields = append(fields, zap.String(FieldTenantID, v.(string)))
	}
	if v := ctx.Value(contextKey(FieldUserID)); v != nil {
		fields = append(fields, zap.String(FieldUserID, v.(string)))
	}
	if v := ctx.Value(contextKey(FieldTraceID)); v != nil {
		fields = append(fields, zap.String(FieldTraceID, v.(string)))
	}

	if len(fields) == 0 {
		return log
	}
	return log.With(fields...)
}

// WithRequestID returns a new context containing the given request ID.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, contextKey(FieldRequestID), requestID)
}

// WithTenantID returns a new context containing the given tenant ID.
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, contextKey(FieldTenantID), tenantID)
}

// WithUserID returns a new context containing the given user ID.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, contextKey(FieldUserID), userID)
}

// FromContext extracts a logger stored in the context, or returns the fallback.
func FromContext(ctx context.Context, fallback *zap.Logger) *zap.Logger {
	if l, ok := ctx.Value(loggerKey).(*zap.Logger); ok {
		return l
	}
	return fallback
}

// InjectLogger stores a logger in the context.
func InjectLogger(ctx context.Context, log *zap.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, log)
}
