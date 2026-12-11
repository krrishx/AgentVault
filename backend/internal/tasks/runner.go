package tasks

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"agentvault/backend/internal/config"
	"agentvault/backend/internal/domain"
	"agentvault/backend/internal/observability"
	"agentvault/backend/internal/sandbox"
	"agentvault/backend/internal/store"
)

// Runner drives asynchronous task provisioning, observation, and verified cleanup.
type Runner struct {
	cfg     *config.Config
	store   store.Store
	adapter sandbox.Adapter
	metrics *observability.Metrics
}

// NewRunner creates a new Runner.
func NewRunner(cfg *config.Config, st store.Store, adapter sandbox.Adapter, metrics *observability.Metrics) *Runner {
	return &Runner{
		cfg:     cfg,
		store:   st,
		adapter: adapter,
		metrics: metrics,
	}
}

// ExecuteAsync launches the sandbox lifecycle in the background for an admitted task.
func (r *Runner) ExecuteAsync(task *domain.Task) {
	if r.adapter == nil {
		return
	}
	go r.run(context.Background(), task)
}

func (r *Runner) run(ctx context.Context, task *domain.Task) {
	corrID := task.CorrelationID
	startProvision := time.Now()

	// 1. Move to provisioning
	if _, err := r.store.TransitionTask(ctx, task.ID, domain.TaskStateProvisioning, "Provisioning Agent Sandbox", corrID, nil); err != nil {
		slog.Error("Failed to transition task to provisioning", slog.String("task_id", task.ID), slog.String("error", err.Error()))
		return
	}

	ref, err := r.adapter.Provision(ctx, task)
	if err != nil {
		slog.Warn("Sandbox provisioning failed", slog.String("task_id", task.ID), slog.String("error", err.Error()))
		_, _ = r.store.TransitionTask(ctx, task.ID, domain.TaskStateFailed, "Provisioning failed: "+err.Error(), corrID, &domain.AuditEvent{
			ID:            "aud_" + uuid.New().String(),
			ActorID:       "system",
			TaskID:        &task.ID,
			Action:        "sandbox.provision",
			Outcome:       "ERROR",
			CorrelationID: corrID,
			EvidenceRef:   err.Error(),
			Timestamp:     time.Now().UTC(),
		})
		return
	}

	_ = r.store.SaveSandboxRef(ctx, ref)
	if r.metrics != nil {
		r.metrics.ObserveStartup(time.Since(startProvision))
	}

	// 2. Poll until ready / completed or deadline exceeded
	deadline := time.Now().Add(time.Duration(task.TimeoutSeconds) * time.Second)
	execStart := time.Now()
	readySeen := false

	for time.Now().Before(deadline) {
		obs, err := r.adapter.Observe(ctx, ref, r.cfg.MaxTaskOutputBytes)
		if err == nil {
			if obs.Ready && !readySeen {
				readySeen = true
				_, _ = r.store.TransitionTask(ctx, task.ID, domain.TaskStateReady, "Sandbox ready", corrID, nil)
				_, _ = r.store.TransitionTask(ctx, task.ID, domain.TaskStateRunning, "Executing fixture", corrID, nil)
				execStart = time.Now()
			}
			if obs.Completed {
				if r.metrics != nil {
					r.metrics.ObserveExecution(time.Since(execStart))
				}
				_ = r.store.SaveTaskOutput(ctx, task.ID, obs.ExitCode, obs.Output, obs.Truncated)
				nextState := domain.TaskStateSucceeded
				if obs.ExitCode != 0 {
					nextState = domain.TaskStateFailed
				}
				_, _ = r.store.TransitionTask(ctx, task.ID, nextState, obs.Reason, corrID, nil)
				r.cleanup(ctx, task.ID, ref, corrID)
				return
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Second):
		}
	}

	// 3. Deadline exceeded -> timed_out -> cleanup
	_, _ = r.store.TransitionTask(ctx, task.ID, domain.TaskStateTimedOut, "Task exceeded execution deadline", corrID, nil)
	r.cleanup(ctx, task.ID, ref, corrID)
}

func (r *Runner) cleanup(ctx context.Context, taskID string, ref *domain.SandboxRef, corrID string) {
	cleanupStart := time.Now()
	_, _ = r.store.TransitionTask(ctx, taskID, domain.TaskStateCleanupPending, "Deleting sandbox resources", corrID, nil)

	err := r.adapter.Cleanup(ctx, ref)
	if r.metrics != nil {
		r.metrics.ObserveCleanup(time.Since(cleanupStart))
	}

	if err != nil {
		if r.metrics != nil {
			r.metrics.IncCleanupFailure()
		}
		_ = r.store.UpdateSandboxCleanup(ctx, taskID, "cleanup_failed")
		_, _ = r.store.TransitionTask(ctx, taskID, domain.TaskStateCleanupFailed, "Cleanup verification failed: "+err.Error(), corrID, &domain.AuditEvent{
			ID:            "aud_" + uuid.New().String(),
			ActorID:       "system",
			TaskID:        &taskID,
			Action:        "sandbox.cleanup",
			Outcome:       "ERROR",
			CorrelationID: corrID,
			EvidenceRef:   err.Error(),
			Timestamp:     time.Now().UTC(),
		})
		return
	}

	_ = r.store.UpdateSandboxCleanup(ctx, taskID, "cleaned")
	_, _ = r.store.TransitionTask(ctx, taskID, domain.TaskStateCleaned, "Sandbox resources confirmed absent", corrID, &domain.AuditEvent{
		ID:            "aud_" + uuid.New().String(),
		ActorID:       "system",
		TaskID:        &taskID,
		Action:        "sandbox.cleanup",
		Outcome:       "SUCCESS",
		CorrelationID: corrID,
		Timestamp:     time.Now().UTC(),
	})
}
