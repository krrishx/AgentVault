package store

import (
	"context"
	"errors"

	"agentvault/backend/internal/domain"
)

var (
	ErrNotFound            = errors.New("record not found")
	ErrIdempotencyConflict = errors.New("idempotency key conflict")
	ErrStateConflict       = errors.New("invalid task state transition")
)

// OverviewSummary holds aggregated counts for the dashboard overview endpoint.
type OverviewSummary struct {
	TotalTasks      int            `json:"total_tasks"`
	ActiveSandboxes int            `json:"active_sandboxes"`
	CleanupFailed   int            `json:"cleanup_failed"`
	CountsByState   map[string]int `json:"counts_by_state"`
}

// Store defines the persistence contract for AgentVault's minimal v2.0 backend.
type Store interface {
	EnsureSeedUser(ctx context.Context, user domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)

	CreateTask(ctx context.Context, task *domain.Task, event *domain.TaskEvent, audit *domain.AuditEvent) (*domain.Task, bool, error)
	GetTaskByID(ctx context.Context, id string) (*domain.Task, []domain.TaskEvent, error)
	ListTasks(ctx context.Context, userID, role string, limit, offset int) ([]domain.Task, int, error)
	TransitionTask(ctx context.Context, taskID string, next domain.TaskState, reason, correlationID string, audit *domain.AuditEvent) (*domain.Task, error)
	SaveTaskOutput(ctx context.Context, taskID string, exitCode int, output string, truncated bool) error
	SaveSandboxRef(ctx context.Context, ref *domain.SandboxRef) error
	UpdateSandboxCleanup(ctx context.Context, taskID, cleanupStatus string) error

	RecordAuditEvent(ctx context.Context, event *domain.AuditEvent) error
	ListAuditEvents(ctx context.Context, limit, offset int) ([]domain.AuditEvent, int, error)
	GetOverview(ctx context.Context) (*OverviewSummary, error)
}
