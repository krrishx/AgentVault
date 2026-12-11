package domain

import (
	"fmt"
	"time"
)

// TaskState represents the lifecycle state of a code-execution task (SRS v2.0 Section 4.3).
type TaskState string

const (
	TaskStateQueued         TaskState = "queued"
	TaskStateProvisioning   TaskState = "provisioning"
	TaskStateReady          TaskState = "ready"
	TaskStateRunning        TaskState = "running"
	TaskStateSucceeded      TaskState = "succeeded"
	TaskStateFailed         TaskState = "failed"
	TaskStateTimedOut       TaskState = "timed_out"
	TaskStateBlocked        TaskState = "blocked"
	TaskStateCleanupPending TaskState = "cleanup_pending"
	TaskStateCleaned        TaskState = "cleaned"
	TaskStateCleanupFailed  TaskState = "cleanup_failed"
)

// ValidTaskStates maps all recognized task states.
var ValidTaskStates = map[TaskState]bool{
	TaskStateQueued:         true,
	TaskStateProvisioning:   true,
	TaskStateReady:          true,
	TaskStateRunning:        true,
	TaskStateSucceeded:      true,
	TaskStateFailed:         true,
	TaskStateTimedOut:       true,
	TaskStateBlocked:        true,
	TaskStateCleanupPending: true,
	TaskStateCleaned:        true,
	TaskStateCleanupFailed:  true,
}

// AllowedTransitions enforces the deterministic task state machine.
var AllowedTransitions = map[TaskState]map[TaskState]bool{
	TaskStateQueued: {
		TaskStateProvisioning:   true,
		TaskStateBlocked:        true,
		TaskStateFailed:         true,
		TaskStateCleanupPending: true,
	},
	TaskStateProvisioning: {
		TaskStateReady:          true,
		TaskStateFailed:         true,
		TaskStateTimedOut:       true,
		TaskStateCleanupPending: true,
	},
	TaskStateReady: {
		TaskStateRunning:        true,
		TaskStateFailed:         true,
		TaskStateTimedOut:       true,
		TaskStateCleanupPending: true,
	},
	TaskStateRunning: {
		TaskStateSucceeded:      true,
		TaskStateFailed:         true,
		TaskStateTimedOut:       true,
		TaskStateCleanupPending: true,
	},
	TaskStateSucceeded: {
		TaskStateCleanupPending: true,
	},
	TaskStateFailed: {
		TaskStateCleanupPending: true,
	},
	TaskStateTimedOut: {
		TaskStateCleanupPending: true,
	},
	TaskStateBlocked: {
		TaskStateCleanupPending: true,
	},
	TaskStateCleanupPending: {
		TaskStateCleaned:       true,
		TaskStateCleanupFailed: true,
	},
	TaskStateCleaned:       {}, // Terminal
	TaskStateCleanupFailed: {}, // Terminal
}

// IsValid checks whether the state is a recognized TaskState.
func (s TaskState) IsValid() bool {
	return ValidTaskStates[s]
}

// IsTerminal returns true after sandbox cleanup has been verified or exhausted retries.
func (s TaskState) IsTerminal() bool {
	return s == TaskStateCleaned || s == TaskStateCleanupFailed
}

// CanTransitionTo checks whether transitioning from s to next is permitted.
func (s TaskState) CanTransitionTo(next TaskState) bool {
	if !s.IsValid() || !next.IsValid() {
		return false
	}
	allowed, ok := AllowedTransitions[s]
	if !ok {
		return false
	}
	return allowed[next]
}

// User represents a seeded local operator or viewer account (no public signup in MVP).
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Never serialize password hash to JSON
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// Task represents a bounded code-execution task submitted against an allow-listed profile.
type Task struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	State           TaskState  `json:"state"`
	RuntimeProfile  string     `json:"runtime_profile"`
	Fixture         string     `json:"fixture"`
	ResourceProfile string     `json:"resource_profile"`
	TimeoutSeconds  int        `json:"timeout_seconds"`
	IdempotencyKey  *string    `json:"idempotency_key,omitempty"`
	ExitCode        *int       `json:"exit_code,omitempty"`
	Reason          string     `json:"reason,omitempty"`
	BoundedOutput   string     `json:"bounded_output,omitempty"`
	OutputTruncated bool       `json:"output_truncated"`
	CorrelationID   string     `json:"correlation_id"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TransitionTo updates the task state if valid, returning an error otherwise.
func (t *Task) TransitionTo(next TaskState) error {
	if !t.State.CanTransitionTo(next) {
		return fmt.Errorf("illegal state transition from %s to %s", t.State, next)
	}
	now := time.Now().UTC()
	t.State = next
	t.UpdatedAt = now
	if next == TaskStateRunning && t.StartedAt == nil {
		t.StartedAt = &now
	}
	if next == TaskStateSucceeded || next == TaskStateFailed || next == TaskStateTimedOut || next == TaskStateBlocked {
		t.CompletedAt = &now
	}
	return nil
}

// TaskEvent records a single state transition in the task lifecycle history.
type TaskEvent struct {
	ID            string    `json:"id"`
	TaskID        string    `json:"task_id"`
	FromState     TaskState `json:"from_state"`
	ToState       TaskState `json:"to_state"`
	Reason        string    `json:"reason"`
	CorrelationID string    `json:"correlation_id"`
	CreatedAt     time.Time `json:"created_at"`
}

// SandboxRef tracks the Kubernetes Agent Sandbox resource and its cleanup verification.
type SandboxRef struct {
	ID            string     `json:"id"`
	TaskID        string     `json:"task_id"`
	Namespace     string     `json:"namespace"`
	SandboxRef    string     `json:"sandbox_ref"`
	RuntimeClass  string     `json:"runtime_class"`
	CleanupStatus string     `json:"cleanup_status"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	CleanedAt     *time.Time `json:"cleaned_at,omitempty"`
}

// AuditEvent represents an append-only security or operator action record.
type AuditEvent struct {
	ID            string    `json:"id"`
	ActorID       string    `json:"actor_id"`
	TaskID        *string   `json:"task_id,omitempty"`
	Action        string    `json:"action"`
	Outcome       string    `json:"outcome"`
	CorrelationID string    `json:"correlation_id"`
	EvidenceRef   string    `json:"evidence_ref,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
}
