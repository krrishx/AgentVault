package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strings"
)

type contextKey string

const (
	CorrelationIDKey contextKey = "correlation_id"
)

var (
	bearerRegex = regexp.MustCompile(`(?i)bearer\s+[a-zA-Z0-9_\-\.]+`)
)

// SensitiveKeys lists key names whose values should be redacted automatically.
var SensitiveKeys = map[string]bool{
	"authorization": true,
	"cookie":        true,
	"password":      true,
	"token":         true,
	"secret":        true,
	"api_key":       true,
	"apikey":        true,
	"database_url":  true,
}

// RedactingHandler is an slog.Handler that redacts secrets and extracts correlation IDs.
type RedactingHandler struct {
	next          slog.Handler
	secretsToMask []string
}

// NewRedactingHandler creates a new RedactingHandler.
func NewRedactingHandler(next slog.Handler, secretsToMask []string) *RedactingHandler {
	return &RedactingHandler{
		next:          next,
		secretsToMask: secretsToMask,
	}
}

func (h *RedactingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *RedactingHandler) Handle(ctx context.Context, r slog.Record) error {
	// 1. Extract correlation_id from context if not already in record
	if corrID, ok := ctx.Value(CorrelationIDKey).(string); ok && corrID != "" {
		r.AddAttrs(slog.String("correlation_id", corrID))
	}

	// 2. Redact sensitive attributes
	var redactedAttrs []slog.Attr
	r.Attrs(func(a slog.Attr) bool {
		redactedAttrs = append(redactedAttrs, h.redactAttr(a))
		return true
	})

	// Create a new record with redacted attributes
	newRecord := slog.NewRecord(r.Time, r.Level, h.redactString(r.Message), r.PC)
	newRecord.AddAttrs(redactedAttrs...)

	return h.next.Handle(ctx, newRecord)
}

func (h *RedactingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	redacted := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		redacted[i] = h.redactAttr(a)
	}
	return &RedactingHandler{
		next:          h.next.WithAttrs(redacted),
		secretsToMask: h.secretsToMask,
	}
}

func (h *RedactingHandler) WithGroup(name string) slog.Handler {
	return &RedactingHandler{
		next:          h.next.WithGroup(name),
		secretsToMask: h.secretsToMask,
	}
}

func (h *RedactingHandler) redactAttr(a slog.Attr) slog.Attr {
	keyLower := strings.ToLower(a.Key)
	if SensitiveKeys[keyLower] || strings.Contains(keyLower, "password") || strings.Contains(keyLower, "secret") {
		return slog.String(a.Key, "[REDACTED]")
	}

	if a.Value.Kind() == slog.KindString {
		return slog.String(a.Key, h.redactString(a.Value.String()))
	}

	return a
}

func (h *RedactingHandler) redactString(val string) string {
	res := bearerRegex.ReplaceAllString(val, "Bearer [REDACTED]")
	for _, sec := range h.secretsToMask {
		if sec != "" && strings.Contains(res, sec) {
			res = strings.ReplaceAll(res, sec, "[REDACTED]")
		}
	}
	return res
}

// SetupLogger initializes the global structured logger.
func SetupLogger(levelStr string, secretsToMask []string, out io.Writer) *slog.Logger {
	var lvl slog.Level
	switch strings.ToUpper(levelStr) {
	case "DEBUG":
		lvl = slog.LevelDebug
	case "WARN":
		lvl = slog.LevelWarn
	case "ERROR":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	if out == nil {
		out = os.Stdout
	}

	jsonHandler := slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level: lvl,
	})

	handler := NewRedactingHandler(jsonHandler, secretsToMask)
	logger := slog.New(handler)
	slog.SetDefault(logger)
	return logger
}

// ContextWithCorrelationID returns a new context with the correlation ID attached.
func ContextWithCorrelationID(ctx context.Context, correlationID string) context.Context {
	return context.WithValue(ctx, CorrelationIDKey, correlationID)
}

// CorrelationIDFromContext retrieves the correlation ID from context.
func CorrelationIDFromContext(ctx context.Context) string {
	if val, ok := ctx.Value(CorrelationIDKey).(string); ok {
		return val
	}
	return ""
}
