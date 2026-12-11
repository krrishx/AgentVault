package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentvault/backend/internal/auth"
	"agentvault/backend/internal/config"
	"agentvault/backend/internal/domain"
	"agentvault/backend/internal/logging"
	"agentvault/backend/internal/observability"
	"agentvault/backend/internal/policy"
	"agentvault/backend/internal/store"
	"agentvault/backend/internal/tasks"
)

const maxRequestBodyBytes = 64 * 1024 // 64 KB bound for JSON API requests

// APIError is the standard machine-readable error payload (SRS Section 9.4).
type APIError struct {
	Code          string `json:"code"`
	Message       string `json:"message"`
	CorrelationID string `json:"correlation_id,omitempty"`
}

// Handler bundles dependencies for all REST endpoints.
type Handler struct {
	cfg     *config.Config
	store   store.Store
	runner  *tasks.Runner
	metrics *observability.Metrics
}

// New creates a new Handler.
func New(cfg *config.Config, st store.Store, runner *tasks.Runner, metrics *observability.Metrics) *Handler {
	return &Handler{
		cfg:     cfg,
		store:   st,
		runner:  runner,
		metrics: metrics,
	}
}

// RequireAuth verifies the Bearer JWT and injects UserClaims into the request context.
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := auth.ExtractBearerToken(r)
		if token == "" {
			writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication token is required")
			return
		}

		claims, err := auth.VerifyToken(h.cfg.JWTSecret, token)
		if err != nil {
			writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Invalid or expired authentication token")
			return
		}

		ctx := auth.ContextWithUser(r.Context(), claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole enforces that the authenticated user has the required role.
func (h *Handler) RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.UserFromContext(r.Context())
		if !ok {
			writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication required")
			return
		}
		if claims.Role != role {
			_ = h.store.RecordAuditEvent(r.Context(), &domain.AuditEvent{
				ID:            "aud_" + uuid.New().String(),
				ActorID:       claims.UserID,
				Action:        r.Method + " " + r.URL.Path,
				Outcome:       "DENY",
				CorrelationID: logging.CorrelationIDFromContext(r.Context()),
				Timestamp:     time.Now().UTC(),
			})
			writeError(w, r, http.StatusForbidden, "ACCESS_DENIED", "Insufficient role permissions for this action")
			return
		}
		next(w, r)
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

// Login handles POST /api/v1/auth/login for seeded users.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		writeError(w, r, http.StatusBadRequest, "INVALID_TASK_SPEC", "email and password are required")
		return
	}

	user, err := h.store.GetUserByEmail(r.Context(), req.Email)
	if err != nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		_ = h.store.RecordAuditEvent(r.Context(), &domain.AuditEvent{
			ID:            "aud_" + uuid.New().String(),
			ActorID:       req.Email,
			Action:        "auth.login",
			Outcome:       "DENY",
			CorrelationID: logging.CorrelationIDFromContext(r.Context()),
			Timestamp:     time.Now().UTC(),
		})
		writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Invalid email or password")
		return
	}

	token, exp, err := auth.SignToken(h.cfg.JWTSecret, user.ID, user.Email, user.Role, 12*time.Hour)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "CONTROL_PLANE_ERROR", "Failed to issue session token")
		return
	}

	_ = h.store.RecordAuditEvent(r.Context(), &domain.AuditEvent{
		ID:            "aud_" + uuid.New().String(),
		ActorID:       user.ID,
		Action:        "auth.login",
		Outcome:       "ALLOW",
		CorrelationID: logging.CorrelationIDFromContext(r.Context()),
		Timestamp:     time.Now().UTC(),
	})

	var resp loginResponse
	resp.Token = token
	resp.ExpiresAt = exp
	resp.User.ID = user.ID
	resp.User.Email = user.Email
	resp.User.Role = user.Role

	writeJSON(w, http.StatusOK, resp)
}

type createTaskRequest struct {
	RuntimeProfile  string  `json:"runtime_profile"`
	Fixture         string  `json:"fixture"`
	ResourceProfile string  `json:"resource_profile"`
	TimeoutSeconds  int     `json:"timeout_seconds"`
	IdempotencyKey  *string `json:"idempotency_key,omitempty"`
}

// CreateTask handles POST /api/v1/tasks.
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication required")
		return
	}

	var req createTaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	corrID := logging.CorrelationIDFromContext(r.Context())
	resolvedTimeout, err := policy.Evaluate(policy.TaskInput{
		RuntimeProfile:  req.RuntimeProfile,
		Fixture:         req.Fixture,
		ResourceProfile: req.ResourceProfile,
		TimeoutSeconds:  req.TimeoutSeconds,
	}, h.cfg.DefaultTimeoutSeconds, h.cfg.MaxTimeoutSeconds)
	if err != nil {
		if h.metrics != nil {
			h.metrics.IncTaskSubmission("rejected")
		}
		var decErr *policy.DecisionError
		if errors.As(err, &decErr) {
			_ = h.store.RecordAuditEvent(r.Context(), &domain.AuditEvent{
				ID:            "aud_" + uuid.New().String(),
				ActorID:       claims.UserID,
				Action:        "task.submit",
				Outcome:       "DENY",
				CorrelationID: corrID,
				EvidenceRef:   decErr.Message,
				Timestamp:     time.Now().UTC(),
			})
			status := http.StatusUnprocessableEntity
			if decErr.Code == "INVALID_TASK_SPEC" {
				status = http.StatusBadRequest
			}
			writeError(w, r, status, decErr.Code, decErr.Message)
			return
		}
		writeError(w, r, http.StatusBadRequest, "INVALID_TASK_SPEC", err.Error())
		return
	}

	resProfile := req.ResourceProfile
	if resProfile == "" {
		resProfile = "small-v1"
	}

	now := time.Now().UTC()
	taskID := "task_" + uuid.New().String()
	task := &domain.Task{
		ID:              taskID,
		UserID:          claims.UserID,
		State:           domain.TaskStateQueued,
		RuntimeProfile:  req.RuntimeProfile,
		Fixture:         req.Fixture,
		ResourceProfile: resProfile,
		TimeoutSeconds:  resolvedTimeout,
		IdempotencyKey:  req.IdempotencyKey,
		Reason:          "Task admitted by policy",
		CorrelationID:   corrID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	event := &domain.TaskEvent{
		ID:            "tev_" + uuid.New().String(),
		TaskID:        taskID,
		FromState:     "",
		ToState:       domain.TaskStateQueued,
		Reason:        "Task admitted by policy",
		CorrelationID: corrID,
		CreatedAt:     now,
	}

	audit := &domain.AuditEvent{
		ID:            "aud_" + uuid.New().String(),
		ActorID:       claims.UserID,
		TaskID:        &taskID,
		Action:        "task.submit",
		Outcome:       "ALLOW",
		CorrelationID: corrID,
		Timestamp:     now,
	}

	saved, duplicate, err := h.store.CreateTask(r.Context(), task, event, audit)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "CONTROL_PLANE_ERROR", "Failed to persist task")
		return
	}

	if !duplicate {
		if h.metrics != nil {
			h.metrics.IncTaskSubmission("accepted")
		}
		if h.runner != nil {
			h.runner.ExecuteAsync(saved)
		}
	}

	writeJSON(w, http.StatusAccepted, map[string]any{
		"task":       saved,
		"idempotent": duplicate,
	})
}

// ListTasks handles GET /api/v1/tasks with bounded pagination.
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication required")
		return
	}

	limit, offset := parsePagination(r)
	tasks, total, err := h.store.ListTasks(r.Context(), claims.UserID, claims.Role, limit, offset)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "CONTROL_PLANE_ERROR", "Failed to list tasks")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"tasks":  tasks,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GetTask handles GET /api/v1/tasks/{id} with object-level ownership checks.
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication required")
		return
	}

	taskID := r.PathValue("id")
	task, events, err := h.store.GetTaskByID(r.Context(), taskID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "ACCESS_DENIED", "Task not found or not accessible")
		return
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "CONTROL_PLANE_ERROR", "Failed to load task")
		return
	}

	if claims.Role != "operator" && task.UserID != claims.UserID {
		writeError(w, r, http.StatusForbidden, "ACCESS_DENIED", "Task not found or not accessible")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"task":   task,
		"events": events,
	})
}

// TerminateTask handles POST /api/v1/tasks/{id}/terminate (operator only).
func (h *Handler) TerminateTask(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, r, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication required")
		return
	}

	taskID := r.PathValue("id")
	corrID := logging.CorrelationIDFromContext(r.Context())

	audit := &domain.AuditEvent{
		ID:            "aud_" + uuid.New().String(),
		ActorID:       claims.UserID,
		TaskID:        &taskID,
		Action:        "task.terminate",
		Outcome:       "ALLOW",
		CorrelationID: corrID,
		Timestamp:     time.Now().UTC(),
	}

	updated, err := h.store.TransitionTask(
		r.Context(),
		taskID,
		domain.TaskStateCleanupPending,
		"Termination requested by operator",
		corrID,
		audit,
	)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "ACCESS_DENIED", "Task not found")
		return
	}
	if errors.Is(err, store.ErrStateConflict) {
		writeError(w, r, http.StatusConflict, "STATE_CONFLICT", "Task cannot be terminated from its current state")
		return
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "CONTROL_PLANE_ERROR", "Failed to request termination")
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]any{
		"task": updated,
	})
}

// Overview handles GET /api/v1/overview.
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	summary, err := h.store.GetOverview(r.Context())
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "CONTROL_PLANE_ERROR", "Failed to load overview")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"environment": h.cfg.Environment,
		"summary":     summary,
	})
}

// ListSecurityEvents handles GET /api/v1/security/events.
func (h *Handler) ListSecurityEvents(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	events, total, err := h.store.ListAuditEvents(r.Context(), limit, offset)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "CONTROL_PLANE_ERROR", "Failed to load security events")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"events": events,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, r, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Request body exceeds maximum allowed size")
			return false
		}
		if errors.Is(err, io.EOF) {
			writeError(w, r, http.StatusBadRequest, "INVALID_TASK_SPEC", "Request body cannot be empty")
			return false
		}
		writeError(w, r, http.StatusBadRequest, "INVALID_TASK_SPEC", "Invalid JSON payload: "+err.Error())
		return false
	}
	return true
}

func parsePagination(r *http.Request) (int, int) {
	limit := 20
	offset := 0

	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			if l > 100 {
				l = 100
			}
			limit = l
		}
	}
	if oStr := r.URL.Query().Get("offset"); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			offset = o
		}
	}
	return limit, offset
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeJSON(w, status, APIError{
		Code:          code,
		Message:       message,
		CorrelationID: logging.CorrelationIDFromContext(r.Context()),
	})
}
