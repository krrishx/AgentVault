package domain

import (
	"testing"
)

func TestTaskStateTransitions(t *testing.T) {
	tests := []struct {
		name      string
		initial   TaskState
		next      TaskState
		wantValid bool
	}{
		// Valid transitions
		{"queued to provisioning", TaskStateQueued, TaskStateProvisioning, true},
		{"queued to blocked", TaskStateQueued, TaskStateBlocked, true},
		{"provisioning to ready", TaskStateProvisioning, TaskStateReady, true},
		{"provisioning to failed", TaskStateProvisioning, TaskStateFailed, true},
		{"ready to running", TaskStateReady, TaskStateRunning, true},
		{"running to succeeded", TaskStateRunning, TaskStateSucceeded, true},
		{"running to failed", TaskStateRunning, TaskStateFailed, true},
		{"running to timed_out", TaskStateRunning, TaskStateTimedOut, true},
		{"succeeded to cleanup_pending", TaskStateSucceeded, TaskStateCleanupPending, true},
		{"failed to cleanup_pending", TaskStateFailed, TaskStateCleanupPending, true},
		{"timed_out to cleanup_pending", TaskStateTimedOut, TaskStateCleanupPending, true},
		{"blocked to cleanup_pending", TaskStateBlocked, TaskStateCleanupPending, true},
		{"cleanup_pending to cleaned", TaskStateCleanupPending, TaskStateCleaned, true},
		{"cleanup_pending to cleanup_failed", TaskStateCleanupPending, TaskStateCleanupFailed, true},

		// Illegal transitions
		{"queued directly to running", TaskStateQueued, TaskStateRunning, false},
		{"queued directly to succeeded", TaskStateQueued, TaskStateSucceeded, false},
		{"succeeded back to running", TaskStateSucceeded, TaskStateRunning, false},
		{"cleaned to running", TaskStateCleaned, TaskStateRunning, false},
		{"cleanup_failed to cleaned", TaskStateCleanupFailed, TaskStateCleaned, false},
		{"unknown state to running", TaskState("unknown"), TaskStateRunning, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.initial.CanTransitionTo(tt.next)
			if got != tt.wantValid {
				t.Errorf("CanTransitionTo(%s -> %s) = %v; want %v", tt.initial, tt.next, got, tt.wantValid)
			}

			task := &Task{
				ID:    "task_123",
				State: tt.initial,
			}
			err := task.TransitionTo(tt.next)
			if tt.wantValid && err != nil {
				t.Errorf("TransitionTo(%s -> %s) unexpectedly failed: %v", tt.initial, tt.next, err)
			}
			if !tt.wantValid && err == nil {
				t.Errorf("TransitionTo(%s -> %s) expected error but succeeded", tt.initial, tt.next)
			}
		})
	}
}
