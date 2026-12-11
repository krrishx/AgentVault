package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetricsExposition(t *testing.T) {
	m := NewMetrics()
	m.IncHTTPRequest("GET", "/api/v1/health/live", 200)
	m.IncTaskSubmission("accepted")
	m.SetActiveSandboxes(2)
	m.ObserveStartup(150 * time.Millisecond)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr := httptest.NewRecorder()
	m.Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rr.Code)
	}

	body := rr.Body.String()
	expected := []string{
		`agentvault_http_requests_total{method="GET",route="/api/v1/health/live",status_class="2xx"} 1`,
		`agentvault_task_submissions_total{outcome="accepted"} 1`,
		`agentvault_active_sandboxes 2`,
		`agentvault_sandbox_startup_seconds_count 1`,
	}
	for _, want := range expected {
		if !strings.Contains(body, want) {
			t.Errorf("metrics output missing %q\nGot:\n%s", want, body)
		}
	}
}
