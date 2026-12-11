package policy

import (
	"errors"
	"testing"
)

func TestEvaluatePolicy(t *testing.T) {
	tests := []struct {
		name        string
		input       TaskInput
		wantTimeout int
		wantCode    string
	}{
		{
			name: "valid task with explicit timeout",
			input: TaskInput{
				RuntimeProfile:  "python-basic-v1",
				Fixture:         "hello-world",
				ResourceProfile: "small-v1",
				TimeoutSeconds:  30,
			},
			wantTimeout: 30,
		},
		{
			name: "valid task defaults timeout when 0",
			input: TaskInput{
				RuntimeProfile:  "bash-restricted-v1",
				Fixture:         "unit-test",
				ResourceProfile: "medium-v1",
				TimeoutSeconds:  0,
			},
			wantTimeout: 30,
		},
		{
			name: "missing runtime profile",
			input: TaskInput{
				Fixture: "hello-world",
			},
			wantCode: "INVALID_TASK_SPEC",
		},
		{
			name: "disallowed runtime profile",
			input: TaskInput{
				RuntimeProfile: "privileged-root-shell",
				Fixture:        "hello-world",
			},
			wantCode: "POLICY_DENIED",
		},
		{
			name: "disallowed fixture",
			input: TaskInput{
				RuntimeProfile: "python-basic-v1",
				Fixture:        "arbitrary-script",
			},
			wantCode: "POLICY_DENIED",
		},
		{
			name: "disallowed resource profile",
			input: TaskInput{
				RuntimeProfile:  "python-basic-v1",
				Fixture:         "hello-world",
				ResourceProfile: "gpu-huge-v99",
			},
			wantCode: "POLICY_DENIED",
		},
		{
			name: "timeout exceeds server maximum",
			input: TaskInput{
				RuntimeProfile:  "python-basic-v1",
				Fixture:         "hello-world",
				ResourceProfile: "small-v1",
				TimeoutSeconds:  999,
			},
			wantCode: "POLICY_DENIED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Evaluate(tt.input, 30, 60)
			if tt.wantCode == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if got != tt.wantTimeout {
					t.Errorf("expected timeout %d, got %d", tt.wantTimeout, got)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error code %s, got nil", tt.wantCode)
			}
			var decErr *DecisionError
			if !errors.As(err, &decErr) {
				t.Fatalf("expected DecisionError, got %T", err)
			}
			if decErr.Code != tt.wantCode {
				t.Errorf("expected code %s, got %s", tt.wantCode, decErr.Code)
			}
		})
	}
}
