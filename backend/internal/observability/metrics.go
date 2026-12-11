package observability

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Metrics provides lightweight, thread-safe Prometheus exposition without high-cardinality labels.
type Metrics struct {
	mu              sync.RWMutex
	httpRequests    map[string]*atomic.Int64
	taskSubmissions map[string]*atomic.Int64
	activeSandboxes atomic.Int64
	cleanupFailures atomic.Int64

	startupSum   atomic.Int64 // stored in microseconds
	startupCount atomic.Int64

	execSum   atomic.Int64 // stored in microseconds
	execCount atomic.Int64

	cleanupSum   atomic.Int64 // stored in microseconds
	cleanupCount atomic.Int64
}

// NewMetrics creates a new Metrics registry.
func NewMetrics() *Metrics {
	return &Metrics{
		httpRequests:    make(map[string]*atomic.Int64),
		taskSubmissions: make(map[string]*atomic.Int64),
	}
}

func (m *Metrics) IncHTTPRequest(method, route string, status int) {
	statusClass := fmt.Sprintf("%dxx", status/100)
	key := fmt.Sprintf(`method="%s",route="%s",status_class="%s"`, method, route, statusClass)

	m.mu.RLock()
	counter, ok := m.httpRequests[key]
	m.mu.RUnlock()
	if !ok {
		m.mu.Lock()
		counter, ok = m.httpRequests[key]
		if !ok {
			counter = &atomic.Int64{}
			m.httpRequests[key] = counter
		}
		m.mu.Unlock()
	}
	counter.Add(1)
}

func (m *Metrics) IncTaskSubmission(outcome string) {
	key := fmt.Sprintf(`outcome="%s"`, outcome)
	m.mu.RLock()
	counter, ok := m.taskSubmissions[key]
	m.mu.RUnlock()
	if !ok {
		m.mu.Lock()
		counter, ok = m.taskSubmissions[key]
		if !ok {
			counter = &atomic.Int64{}
			m.taskSubmissions[key] = counter
		}
		m.mu.Unlock()
	}
	counter.Add(1)
}

func (m *Metrics) SetActiveSandboxes(n int64) {
	m.activeSandboxes.Store(n)
}

func (m *Metrics) IncCleanupFailure() {
	m.cleanupFailures.Add(1)
}

func (m *Metrics) ObserveStartup(d time.Duration) {
	m.startupSum.Add(d.Microseconds())
	m.startupCount.Add(1)
}

func (m *Metrics) ObserveExecution(d time.Duration) {
	m.execSum.Add(d.Microseconds())
	m.execCount.Add(1)
}

func (m *Metrics) ObserveCleanup(d time.Duration) {
	m.cleanupSum.Add(d.Microseconds())
	m.cleanupCount.Add(1)
}

// Handler serves GET /metrics in Prometheus text exposition format.
func (m *Metrics) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder

		b.WriteString("# HELP agentvault_http_requests_total Total HTTP requests by method, route, and status class.\n")
		b.WriteString("# TYPE agentvault_http_requests_total counter\n")
		m.mu.RLock()
		httpKeys := make([]string, 0, len(m.httpRequests))
		for k := range m.httpRequests {
			httpKeys = append(httpKeys, k)
		}
		sort.Strings(httpKeys)
		for _, k := range httpKeys {
			fmt.Fprintf(&b, "agentvault_http_requests_total{%s} %d\n", k, m.httpRequests[k].Load())
		}

		b.WriteString("# HELP agentvault_task_submissions_total Task submissions by bounded outcome.\n")
		b.WriteString("# TYPE agentvault_task_submissions_total counter\n")
		subKeys := make([]string, 0, len(m.taskSubmissions))
		for k := range m.taskSubmissions {
			subKeys = append(subKeys, k)
		}
		sort.Strings(subKeys)
		for _, k := range subKeys {
			fmt.Fprintf(&b, "agentvault_task_submissions_total{%s} %d\n", k, m.taskSubmissions[k].Load())
		}
		m.mu.RUnlock()

		b.WriteString("# HELP agentvault_active_sandboxes Current active sandbox count.\n")
		b.WriteString("# TYPE agentvault_active_sandboxes gauge\n")
		fmt.Fprintf(&b, "agentvault_active_sandboxes %d\n", m.activeSandboxes.Load())

		b.WriteString("# HELP agentvault_cleanup_failures_total Total number of sandbox cleanup failures.\n")
		b.WriteString("# TYPE agentvault_cleanup_failures_total counter\n")
		fmt.Fprintf(&b, "agentvault_cleanup_failures_total %d\n", m.cleanupFailures.Load())

		b.WriteString("# HELP agentvault_sandbox_startup_seconds Sandbox startup latency summary.\n")
		b.WriteString("# TYPE agentvault_sandbox_startup_seconds summary\n")
		fmt.Fprintf(&b, "agentvault_sandbox_startup_seconds_sum %f\n", float64(m.startupSum.Load())/1e6)
		fmt.Fprintf(&b, "agentvault_sandbox_startup_seconds_count %d\n", m.startupCount.Load())

		b.WriteString("# HELP agentvault_task_execution_seconds Task execution duration summary.\n")
		b.WriteString("# TYPE agentvault_task_execution_seconds summary\n")
		fmt.Fprintf(&b, "agentvault_task_execution_seconds_sum %f\n", float64(m.execSum.Load())/1e6)
		fmt.Fprintf(&b, "agentvault_task_execution_seconds_count %d\n", m.execCount.Load())

		b.WriteString("# HELP agentvault_cleanup_duration_seconds Sandbox cleanup duration summary.\n")
		b.WriteString("# TYPE agentvault_cleanup_duration_seconds summary\n")
		fmt.Fprintf(&b, "agentvault_cleanup_duration_seconds_sum %f\n", float64(m.cleanupSum.Load())/1e6)
		fmt.Fprintf(&b, "agentvault_cleanup_duration_seconds_count %d\n", m.cleanupCount.Load())

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(b.String()))
	}
}
