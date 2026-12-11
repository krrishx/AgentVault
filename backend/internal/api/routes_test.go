package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"agentvault/backend/internal/auth"
	"agentvault/backend/internal/config"
	"agentvault/backend/internal/domain"
	"agentvault/backend/internal/observability"
	"agentvault/backend/internal/store"
)

func setupTestRouter(t *testing.T) (http.Handler, *store.MemoryStore) {
	t.Helper()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}

	st := store.NewMemoryStore()
	opHash, _ := auth.HashPassword("op-pass")
	vwHash, _ := auth.HashPassword("vw-pass")

	_ = st.EnsureSeedUser(context.Background(), domain.User{
		ID:           "user_op",
		Email:        "operator@agentvault.local",
		PasswordHash: opHash,
		Role:         "operator",
		Status:       "active",
		CreatedAt:    time.Now().UTC(),
	})
	_ = st.EnsureSeedUser(context.Background(), domain.User{
		ID:           "user_vw",
		Email:        "viewer@agentvault.local",
		PasswordHash: vwHash,
		Role:         "viewer",
		Status:       "active",
		CreatedAt:    time.Now().UTC(),
	})

	metrics := observability.NewMetrics()
	router := CorrelationIDMiddleware(NewRouter(cfg, nil, st, nil, metrics))
	return router, st
}

func loginForToken(t *testing.T, router http.Handler, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"email":    email,
		"password": password,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("login for %s failed with status %d: %s", email, rr.Code, rr.Body.String())
	}

	var resp struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	return resp.Token
}

func TestTaskLifecycleAndRBAC(t *testing.T) {
	router, _ := setupTestRouter(t)

	// 1. Unauthenticated request must fail with 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	unauthRR := httptest.NewRecorder()
	router.ServeHTTP(unauthRR, unauthReq)
	if unauthRR.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for unauthenticated request, got %d", unauthRR.Code)
	}

	opToken := loginForToken(t, router, "operator@agentvault.local", "op-pass")
	vwToken := loginForToken(t, router, "viewer@agentvault.local", "vw-pass")

	// 2. Policy denial for disallowed runtime profile
	badBody := []byte(`{"runtime_profile":"privileged-docker","fixture":"hello-world"}`)
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(badBody))
	badReq.Header.Set("Authorization", "Bearer "+vwToken)
	badRR := httptest.NewRecorder()
	router.ServeHTTP(badRR, badReq)
	if badRR.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422 POLICY_DENIED, got %d: %s", badRR.Code, badRR.Body.String())
	}

	// 3. Viewer submits valid task with idempotency_key
	goodBody := []byte(`{"runtime_profile":"python-basic-v1","fixture":"hello-world","timeout_seconds":30,"resource_profile":"small-v1","idempotency_key":"demo-001"}`)
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(goodBody))
	req1.Header.Set("Authorization", "Bearer "+vwToken)
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted, got %d: %s", rr1.Code, rr1.Body.String())
	}

	var createResp1 struct {
		Task       domain.Task `json:"task"`
		Idempotent bool        `json:"idempotent"`
	}
	_ = json.NewDecoder(rr1.Body).Decode(&createResp1)
	if createResp1.Idempotent {
		t.Error("expected first submission idempotent=false")
	}

	// 4. Replay same idempotency_key -> returns same task ID
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(goodBody))
	req2.Header.Set("Authorization", "Bearer "+vwToken)
	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req2)
	var createResp2 struct {
		Task       domain.Task `json:"task"`
		Idempotent bool        `json:"idempotent"`
	}
	_ = json.NewDecoder(rr2.Body).Decode(&createResp2)
	if !createResp2.Idempotent || createResp2.Task.ID != createResp1.Task.ID {
		t.Errorf("expected idempotent replay of task %s, got %s (idempotent=%v)", createResp1.Task.ID, createResp2.Task.ID, createResp2.Idempotent)
	}

	// 5. Viewer cannot terminate task (403 ACCESS_DENIED)
	termVwReq := httptest.NewRequest(http.MethodPost, "/api/v1/tasks/"+createResp1.Task.ID+"/terminate", nil)
	termVwReq.Header.Set("Authorization", "Bearer "+vwToken)
	termVwRR := httptest.NewRecorder()
	router.ServeHTTP(termVwRR, termVwReq)
	if termVwRR.Code != http.StatusForbidden {
		t.Errorf("expected 403 for viewer terminate attempt, got %d", termVwRR.Code)
	}

	// 6. Operator terminates task (202 Accepted -> cleanup_pending)
	termOpReq := httptest.NewRequest(http.MethodPost, "/api/v1/tasks/"+createResp1.Task.ID+"/terminate", nil)
	termOpReq.Header.Set("Authorization", "Bearer "+opToken)
	termOpRR := httptest.NewRecorder()
	router.ServeHTTP(termOpRR, termOpReq)
	if termOpRR.Code != http.StatusAccepted {
		t.Fatalf("expected 202 for operator terminate, got %d: %s", termOpRR.Code, termOpRR.Body.String())
	}

	var termResp struct {
		Task domain.Task `json:"task"`
	}
	_ = json.NewDecoder(termOpRR.Body).Decode(&termResp)
	if termResp.Task.State != domain.TaskStateCleanupPending {
		t.Errorf("expected task state cleanup_pending, got %s", termResp.Task.State)
	}

	// 7. Overview & Security events endpoints return live counts
	ovReq := httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil)
	ovReq.Header.Set("Authorization", "Bearer "+opToken)
	ovRR := httptest.NewRecorder()
	router.ServeHTTP(ovRR, ovReq)
	if ovRR.Code != http.StatusOK {
		t.Errorf("expected 200 for overview, got %d", ovRR.Code)
	}

	evReq := httptest.NewRequest(http.MethodGet, "/api/v1/security/events", nil)
	evReq.Header.Set("Authorization", "Bearer "+opToken)
	evRR := httptest.NewRecorder()
	router.ServeHTTP(evRR, evReq)
	if evRR.Code != http.StatusOK {
		t.Errorf("expected 200 for security events, got %d", evRR.Code)
	}
}
