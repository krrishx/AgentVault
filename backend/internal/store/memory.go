package store

import (
	"context"
	"sort"
	"sync"

	"agentvault/backend/internal/domain"
)

// MemoryStore is a thread-safe in-memory implementation of Store for unit testing.
type MemoryStore struct {
	mu          sync.RWMutex
	users       map[string]domain.User
	tasks       map[string]domain.Task
	taskEvents  map[string][]domain.TaskEvent
	auditEvents []domain.AuditEvent
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:      make(map[string]domain.User),
		tasks:      make(map[string]domain.Task),
		taskEvents: make(map[string][]domain.TaskEvent),
	}
}

func (m *MemoryStore) EnsureSeedUser(_ context.Context, user domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.users[user.Email]; !exists {
		m.users[user.Email] = user
	}
	return nil
}

func (m *MemoryStore) GetUserByEmail(_ context.Context, email string) (*domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[email]
	if !ok {
		return nil, ErrNotFound
	}
	return &u, nil
}

func (m *MemoryStore) CreateTask(_ context.Context, task *domain.Task, event *domain.TaskEvent, audit *domain.AuditEvent) (*domain.Task, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if task.IdempotencyKey != nil && *task.IdempotencyKey != "" {
		for _, existing := range m.tasks {
			if existing.UserID == task.UserID && existing.IdempotencyKey != nil && *existing.IdempotencyKey == *task.IdempotencyKey {
				copyTask := existing
				return &copyTask, true, nil
			}
		}
	}

	copyTask := *task
	m.tasks[task.ID] = copyTask
	if event != nil {
		m.taskEvents[task.ID] = append(m.taskEvents[task.ID], *event)
	}
	if audit != nil {
		m.auditEvents = append(m.auditEvents, *audit)
	}
	return &copyTask, false, nil
}

func (m *MemoryStore) GetTaskByID(_ context.Context, id string) (*domain.Task, []domain.TaskEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tasks[id]
	if !ok {
		return nil, nil, ErrNotFound
	}
	events := append([]domain.TaskEvent(nil), m.taskEvents[id]...)
	return &t, events, nil
}

func (m *MemoryStore) ListTasks(_ context.Context, userID, role string, limit, offset int) ([]domain.Task, int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var filtered []domain.Task
	for _, t := range m.tasks {
		if role == "operator" || t.UserID == userID {
			filtered = append(filtered, t)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	total := len(filtered)
	if offset >= total {
		return []domain.Task{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return filtered[offset:end], total, nil
}

func (m *MemoryStore) TransitionTask(_ context.Context, taskID string, next domain.TaskState, reason, correlationID string, audit *domain.AuditEvent) (*domain.Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, ok := m.tasks[taskID]
	if !ok {
		return nil, ErrNotFound
	}

	prev := t.State
	if err := t.TransitionTo(next); err != nil {
		return nil, ErrStateConflict
	}
	if reason != "" {
		t.Reason = reason
	}
	m.tasks[taskID] = t

	m.taskEvents[taskID] = append(m.taskEvents[taskID], domain.TaskEvent{
		ID:            "tev_" + taskID + "_" + string(next),
		TaskID:        taskID,
		FromState:     prev,
		ToState:       next,
		Reason:        reason,
		CorrelationID: correlationID,
		CreatedAt:     t.UpdatedAt,
	})

	if audit != nil {
		m.auditEvents = append(m.auditEvents, *audit)
	}

	return &t, nil
}

func (m *MemoryStore) SaveTaskOutput(_ context.Context, taskID string, exitCode int, output string, truncated bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tasks[taskID]
	if !ok {
		return ErrNotFound
	}
	t.ExitCode = &exitCode
	t.BoundedOutput = output
	t.OutputTruncated = truncated
	m.tasks[taskID] = t
	return nil
}

func (m *MemoryStore) SaveSandboxRef(_ context.Context, _ *domain.SandboxRef) error {
	return nil
}

func (m *MemoryStore) UpdateSandboxCleanup(_ context.Context, _, _ string) error {
	return nil
}

func (m *MemoryStore) RecordAuditEvent(_ context.Context, event *domain.AuditEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.auditEvents = append(m.auditEvents, *event)
	return nil
}

func (m *MemoryStore) ListAuditEvents(_ context.Context, limit, offset int) ([]domain.AuditEvent, int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	all := append([]domain.AuditEvent(nil), m.auditEvents...)
	sort.Slice(all, func(i, j int) bool {
		return all[i].Timestamp.After(all[j].Timestamp)
	})

	total := len(all)
	if offset >= total {
		return []domain.AuditEvent{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *MemoryStore) GetOverview(_ context.Context) (*OverviewSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	summary := &OverviewSummary{
		CountsByState: make(map[string]int),
	}
	for _, t := range m.tasks {
		summary.CountsByState[string(t.State)]++
		summary.TotalTasks++
		if t.State == domain.TaskStateProvisioning || t.State == domain.TaskStateReady || t.State == domain.TaskStateRunning {
			summary.ActiveSandboxes++
		}
		if t.State == domain.TaskStateCleanupFailed {
			summary.CleanupFailed++
		}
	}
	return summary, nil
}
