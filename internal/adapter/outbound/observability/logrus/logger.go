package logrus

import (
	"context"
	"io"
	"strings"

	"github.com/halogold/halogold-backend/internal/platform/requestctx"
	"github.com/sirupsen/logrus"
)

// Logger adapts Logrus to the application's structured Logger port and applies
// centralized correlation-ID enrichment and sensitive-field redaction.
type Logger struct {
	base *logrus.Logger
}

// New creates a JSON Logrus logger. Invalid level names fall back to INFO.
func New(level string, output io.Writer) *Logger {
	logger := logrus.New()
	logger.SetOutput(output)
	logger.SetFormatter(&logrus.JSONFormatter{TimestampFormat: "2006-01-02T15:04:05.000Z07:00"})
	parsed, err := logrus.ParseLevel(strings.ToLower(level))
	if err != nil {
		parsed = logrus.InfoLevel
	}
	logger.SetLevel(parsed)
	return &Logger{base: logger}
}

// Trace writes a sanitized structured event at TRACE level.
func (l *Logger) Trace(ctx context.Context, message string, fields map[string]any) {
	l.entry(ctx, fields).Trace(message)
}

// Debug writes a sanitized structured event at DEBUG level.
func (l *Logger) Debug(ctx context.Context, message string, fields map[string]any) {
	l.entry(ctx, fields).Debug(message)
}

// Info writes a sanitized structured event at INFO level.
func (l *Logger) Info(ctx context.Context, message string, fields map[string]any) {
	l.entry(ctx, fields).Info(message)
}

// Warn writes a sanitized structured event at WARN level.
func (l *Logger) Warn(ctx context.Context, message string, fields map[string]any) {
	l.entry(ctx, fields).Warn(message)
}

// Error writes a sanitized structured event at ERROR level and includes the
// technical cause when one is available.
func (l *Logger) Error(ctx context.Context, message string, err error, fields map[string]any) {
	entry := l.entry(ctx, fields)
	if err != nil {
		entry = entry.WithField("error", err.Error())
	}
	entry.Error(message)
}

// entry creates a Logrus entry enriched with sanitized fields and request ID.
func (l *Logger) entry(ctx context.Context, fields map[string]any) *logrus.Entry {
	safe := sanitize(fields)
	if requestID := requestctx.RequestID(ctx); requestID != "" {
		safe["request_id"] = requestID
	}
	return l.base.WithFields(logrus.Fields(safe))
}

// sanitize copies log fields while redacting keys that can contain credentials,
// tokens, authorization headers, or secrets.
func sanitize(fields map[string]any) map[string]any {
	safe := make(map[string]any, len(fields))
	for key, value := range fields {
		lower := strings.ToLower(key)
		if strings.Contains(lower, "password") || strings.Contains(lower, "token") ||
			strings.Contains(lower, "authorization") || strings.Contains(lower, "secret") {
			safe[key] = "[REDACTED]"
			continue
		}
		safe[key] = sanitizeValue(value)
	}
	return safe
}

// sanitizeValue recursively sanitizes nested map and list values before they
// are attached to a structured log entry.
func sanitizeValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return sanitize(typed)
	case []map[string]any:
		result := make([]map[string]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, sanitize(item))
		}
		return result
	default:
		return value
	}
}
