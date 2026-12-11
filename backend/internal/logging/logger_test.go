package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestStructuredLogger_CorrelationIDAndRedaction(t *testing.T) {
	buf := &bytes.Buffer{}
	secrets := []string{"super_confidential_token"}
	logger := SetupLogger("DEBUG", secrets, buf)

	ctx := ContextWithCorrelationID(context.Background(), "corr_test_98765")

	logger.InfoContext(ctx, "Processed task request",
		slog.String("user", "alice"),
		slog.String("authorization", "Bearer top_secret_jwt_token"),
		slog.String("db_password", "db_pass_123"),
		slog.String("custom_field", "has super_confidential_token embedded inside"),
	)

	output := buf.String()
	if !strings.Contains(output, "corr_test_98765") {
		t.Errorf("expected log to contain correlation ID, got: %s", output)
	}

	if strings.Contains(output, "top_secret_jwt_token") {
		t.Errorf("log leaked authorization bearer token: %s", output)
	}

	if strings.Contains(output, "db_pass_123") {
		t.Errorf("log leaked password attribute: %s", output)
	}

	if strings.Contains(output, "super_confidential_token") {
		t.Errorf("log leaked configured secret token: %s", output)
	}

	// Verify valid JSON
	var logMap map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logMap); err != nil {
		t.Fatalf("expected valid JSON log, got error: %v", err)
	}

	if logMap["correlation_id"] != "corr_test_98765" {
		t.Errorf("expected JSON correlation_id to be 'corr_test_98765', got %v", logMap["correlation_id"])
	}

	if logMap["authorization"] != "[REDACTED]" {
		t.Errorf("expected authorization to be [REDACTED], got %v", logMap["authorization"])
	}
}
