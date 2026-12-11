package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"agentvault/backend/internal/database"
	"agentvault/backend/internal/domain"
)

// PostgresStore implements Store backed by PostgreSQL.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore creates a new PostgresStore.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) EnsureSeedUser(ctx context.Context, user domain.User) error {
	const q = `
		INSERT INTO users (id, email, password_hash, role, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (email) DO NOTHING
	`
	_, err := s.db.ExecContext(ctx, q, user.ID, user.Email, user.PasswordHash, user.Role, user.Status, user.CreatedAt)
	if err != nil {
		return fmt.Errorf("ensure seed user %s: %w", user.Email, err)
	}
	return nil
}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, password_hash, role, status, created_at
		FROM users
		WHERE email = $1
	`
	var u domain.User
	err := s.db.QueryRowContext(ctx, q, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}

// CreateTask inserts a new task, its initial task_event, and an audit_event atomically.
// If idempotency_key is already present for this user, it returns the existing task with duplicate=true.
func (s *PostgresStore) CreateTask(ctx context.Context, task *domain.Task, event *domain.TaskEvent, audit *domain.AuditEvent) (*domain.Task, bool, error) {
	var existing *domain.Task
	var isDuplicate bool

	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if task.IdempotencyKey != nil && *task.IdempotencyKey != "" {
			const checkQ = `
				SELECT id, user_id, state, runtime_profile, fixture, resource_profile, timeout_seconds,
				       idempotency_key, exit_code, reason, bounded_output, output_truncated,
				       correlation_id, started_at, completed_at, created_at, updated_at
				FROM tasks
				WHERE user_id = $1 AND idempotency_key = $2
			`
			var t domain.Task
			err := tx.QueryRowContext(ctx, checkQ, task.UserID, *task.IdempotencyKey).Scan(
				&t.ID, &t.UserID, &t.State, &t.RuntimeProfile, &t.Fixture, &t.ResourceProfile,
				&t.TimeoutSeconds, &t.IdempotencyKey, &t.ExitCode, &t.Reason,
				&t.BoundedOutput, &t.OutputTruncated, &t.CorrelationID,
				&t.StartedAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
			)
			if err == nil {
				existing = &t
				isDuplicate = true
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("check idempotency key: %w", err)
			}
		}

		const insertTaskQ = `
			INSERT INTO tasks (
				id, user_id, state, runtime_profile, fixture, resource_profile, timeout_seconds,
				idempotency_key, reason, bounded_output, output_truncated, correlation_id,
				created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		`
		_, err := tx.ExecContext(ctx, insertTaskQ,
			task.ID, task.UserID, string(task.State), task.RuntimeProfile, task.Fixture,
			task.ResourceProfile, task.TimeoutSeconds, task.IdempotencyKey, task.Reason,
			task.BoundedOutput, task.OutputTruncated, task.CorrelationID,
			task.CreatedAt, task.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("insert task: %w", err)
		}

		if event != nil {
			const insertEventQ = `
				INSERT INTO task_events (id, task_id, from_state, to_state, reason, correlation_id, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`
			if _, err := tx.ExecContext(ctx, insertEventQ,
				event.ID, event.TaskID, string(event.FromState), string(event.ToState),
				event.Reason, event.CorrelationID, event.CreatedAt,
			); err != nil {
				return fmt.Errorf("insert task event: %w", err)
			}
		}

		if audit != nil {
			if err := insertAuditTx(ctx, tx, audit); err != nil {
				return err
			}
		}

		existing = task
		return nil
	})

	if err != nil {
		return nil, false, err
	}
	return existing, isDuplicate, nil
}

func (s *PostgresStore) GetTaskByID(ctx context.Context, id string) (*domain.Task, []domain.TaskEvent, error) {
	const taskQ = `
		SELECT id, user_id, state, runtime_profile, fixture, resource_profile, timeout_seconds,
		       idempotency_key, exit_code, reason, bounded_output, output_truncated,
		       correlation_id, started_at, completed_at, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`
	var t domain.Task
	err := s.db.QueryRowContext(ctx, taskQ, id).Scan(
		&t.ID, &t.UserID, &t.State, &t.RuntimeProfile, &t.Fixture, &t.ResourceProfile,
		&t.TimeoutSeconds, &t.IdempotencyKey, &t.ExitCode, &t.Reason,
		&t.BoundedOutput, &t.OutputTruncated, &t.CorrelationID,
		&t.StartedAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get task: %w", err)
	}

	const eventsQ = `
		SELECT id, task_id, from_state, to_state, reason, correlation_id, created_at
		FROM task_events
		WHERE task_id = $1
		ORDER BY created_at ASC
	`
	rows, err := s.db.QueryContext(ctx, eventsQ, id)
	if err != nil {
		return nil, nil, fmt.Errorf("list task events: %w", err)
	}
	defer rows.Close()

	var events []domain.TaskEvent
	for rows.Next() {
		var ev domain.TaskEvent
		if err := rows.Scan(&ev.ID, &ev.TaskID, &ev.FromState, &ev.ToState, &ev.Reason, &ev.CorrelationID, &ev.CreatedAt); err != nil {
			return nil, nil, fmt.Errorf("scan task event: %w", err)
		}
		events = append(events, ev)
	}
	return &t, events, rows.Err()
}

func (s *PostgresStore) ListTasks(ctx context.Context, userID, role string, limit, offset int) ([]domain.Task, int, error) {
	var count int
	var rows *sql.Rows
	var err error

	if role == "operator" {
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks").Scan(&count); err != nil {
			return nil, 0, fmt.Errorf("count tasks: %w", err)
		}
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, user_id, state, runtime_profile, fixture, resource_profile, timeout_seconds,
			       idempotency_key, exit_code, reason, bounded_output, output_truncated,
			       correlation_id, started_at, completed_at, created_at, updated_at
			FROM tasks
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2
		`, limit, offset)
	} else {
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE user_id = $1", userID).Scan(&count); err != nil {
			return nil, 0, fmt.Errorf("count user tasks: %w", err)
		}
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, user_id, state, runtime_profile, fixture, resource_profile, timeout_seconds,
			       idempotency_key, exit_code, reason, bounded_output, output_truncated,
			       correlation_id, started_at, completed_at, created_at, updated_at
			FROM tasks
			WHERE user_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`, userID, limit, offset)
	}

	if err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.State, &t.RuntimeProfile, &t.Fixture, &t.ResourceProfile,
			&t.TimeoutSeconds, &t.IdempotencyKey, &t.ExitCode, &t.Reason,
			&t.BoundedOutput, &t.OutputTruncated, &t.CorrelationID,
			&t.StartedAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	return tasks, count, rows.Err()
}

func (s *PostgresStore) TransitionTask(ctx context.Context, taskID string, next domain.TaskState, reason, correlationID string, audit *domain.AuditEvent) (*domain.Task, error) {
	var updated *domain.Task

	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		const selectQ = `
			SELECT id, user_id, state, runtime_profile, fixture, resource_profile, timeout_seconds,
			       idempotency_key, exit_code, reason, bounded_output, output_truncated,
			       correlation_id, started_at, completed_at, created_at, updated_at
			FROM tasks
			WHERE id = $1
			FOR UPDATE
		`
		var t domain.Task
		err := tx.QueryRowContext(ctx, selectQ, taskID).Scan(
			&t.ID, &t.UserID, &t.State, &t.RuntimeProfile, &t.Fixture, &t.ResourceProfile,
			&t.TimeoutSeconds, &t.IdempotencyKey, &t.ExitCode, &t.Reason,
			&t.BoundedOutput, &t.OutputTruncated, &t.CorrelationID,
			&t.StartedAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock task: %w", err)
		}

		prevState := t.State
		if err := t.TransitionTo(next); err != nil {
			return ErrStateConflict
		}
		if reason != "" {
			t.Reason = reason
		}

		const updateQ = `
			UPDATE tasks
			SET state = $1, reason = $2, started_at = $3, completed_at = $4, updated_at = $5
			WHERE id = $6
		`
		if _, err := tx.ExecContext(ctx, updateQ,
			string(t.State), t.Reason, t.StartedAt, t.CompletedAt, t.UpdatedAt, t.ID,
		); err != nil {
			return fmt.Errorf("update task state: %w", err)
		}

		const eventQ = `
			INSERT INTO task_events (id, task_id, from_state, to_state, reason, correlation_id, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`
		eventID := "tev_" + t.ID + "_" + string(next)
		if _, err := tx.ExecContext(ctx, eventQ,
			eventID, t.ID, string(prevState), string(next), reason, correlationID, t.UpdatedAt,
		); err != nil {
			return fmt.Errorf("insert task transition event: %w", err)
		}

		if audit != nil {
			if err := insertAuditTx(ctx, tx, audit); err != nil {
				return err
			}
		}

		updated = &t
		return nil
	})

	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *PostgresStore) SaveTaskOutput(ctx context.Context, taskID string, exitCode int, output string, truncated bool) error {
	const q = `
		UPDATE tasks
		SET exit_code = $1, bounded_output = $2, output_truncated = $3, updated_at = NOW() AT TIME ZONE 'UTC'
		WHERE id = $4
	`
	_, err := s.db.ExecContext(ctx, q, exitCode, output, truncated, taskID)
	if err != nil {
		return fmt.Errorf("save task output: %w", err)
	}
	return nil
}

func (s *PostgresStore) SaveSandboxRef(ctx context.Context, ref *domain.SandboxRef) error {
	const q = `
		INSERT INTO sandbox_refs (id, task_id, namespace, sandbox_ref, runtime_class, cleanup_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (task_id) DO UPDATE
		SET sandbox_ref = EXCLUDED.sandbox_ref,
		    cleanup_status = EXCLUDED.cleanup_status,
		    updated_at = EXCLUDED.updated_at
	`
	_, err := s.db.ExecContext(ctx, q,
		ref.ID, ref.TaskID, ref.Namespace, ref.SandboxRef, ref.RuntimeClass,
		ref.CleanupStatus, ref.CreatedAt, ref.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("save sandbox ref: %w", err)
	}
	return nil
}

func (s *PostgresStore) UpdateSandboxCleanup(ctx context.Context, taskID, cleanupStatus string) error {
	const q = `
		UPDATE sandbox_refs
		SET cleanup_status = $1,
		    cleaned_at = CASE WHEN $1 = 'cleaned' THEN NOW() AT TIME ZONE 'UTC' ELSE cleaned_at END,
		    updated_at = NOW() AT TIME ZONE 'UTC'
		WHERE task_id = $2
	`
	_, err := s.db.ExecContext(ctx, q, cleanupStatus, taskID)
	if err != nil {
		return fmt.Errorf("update sandbox cleanup: %w", err)
	}
	return nil
}

func (s *PostgresStore) RecordAuditEvent(ctx context.Context, event *domain.AuditEvent) error {
	return database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		return insertAuditTx(ctx, tx, event)
	})
}

func (s *PostgresStore) ListAuditEvents(ctx context.Context, limit, offset int) ([]domain.AuditEvent, int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM audit_events").Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count audit events: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, actor_id, task_id, action, outcome, correlation_id, evidence_ref, timestamp
		FROM audit_events
		ORDER BY timestamp DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()

	events := make([]domain.AuditEvent, 0)
	for rows.Next() {
		var ev domain.AuditEvent
		if err := rows.Scan(&ev.ID, &ev.ActorID, &ev.TaskID, &ev.Action, &ev.Outcome, &ev.CorrelationID, &ev.EvidenceRef, &ev.Timestamp); err != nil {
			return nil, 0, fmt.Errorf("scan audit event: %w", err)
		}
		events = append(events, ev)
	}
	return events, count, rows.Err()
}

func (s *PostgresStore) GetOverview(ctx context.Context) (*OverviewSummary, error) {
	summary := &OverviewSummary{
		CountsByState: make(map[string]int),
	}

	rows, err := s.db.QueryContext(ctx, "SELECT state, COUNT(*) FROM tasks GROUP BY state")
	if err != nil {
		return nil, fmt.Errorf("query task counts: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var state string
		var cnt int
		if err := rows.Scan(&state, &cnt); err != nil {
			return nil, fmt.Errorf("scan task count: %w", err)
		}
		summary.CountsByState[state] = cnt
		summary.TotalTasks += cnt
		if state == string(domain.TaskStateProvisioning) || state == string(domain.TaskStateReady) || state == string(domain.TaskStateRunning) {
			summary.ActiveSandboxes += cnt
		}
		if state == string(domain.TaskStateCleanupFailed) {
			summary.CleanupFailed += cnt
		}
	}

	return summary, rows.Err()
}

func insertAuditTx(ctx context.Context, tx *sql.Tx, ev *domain.AuditEvent) error {
	const q = `
		INSERT INTO audit_events (id, actor_id, task_id, action, outcome, correlation_id, evidence_ref, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := tx.ExecContext(ctx, q,
		ev.ID, ev.ActorID, ev.TaskID, ev.Action, ev.Outcome, ev.CorrelationID, ev.EvidenceRef, ev.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("insert audit event: %w", err)
	}
	return nil
}
