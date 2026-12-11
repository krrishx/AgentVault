package policy

import (
	"fmt"
)

// ResourceLimits defines CPU, memory, and ephemeral storage bounds for an allow-listed profile.
type ResourceLimits struct {
	CPUMillicores      int
	MemoryMB           int
	EphemeralStorageMB int
}

// AllowedRuntimeProfiles lists the approved sandbox runtime profiles for MVP.
var AllowedRuntimeProfiles = map[string]bool{
	"python-basic-v1":    true,
	"bash-restricted-v1": true,
}

// AllowedFixtures lists the approved predefined task fixtures for MVP.
var AllowedFixtures = map[string]bool{
	"hello-world":    true,
	"unit-test":      true,
	"security-probe": true,
}

// AllowedResourceProfiles maps named resource profiles to bounded CPU/RAM/disk limits.
var AllowedResourceProfiles = map[string]ResourceLimits{
	"small-v1": {
		CPUMillicores:      250,
		MemoryMB:           256,
		EphemeralStorageMB: 128,
	},
	"medium-v1": {
		CPUMillicores:      500,
		MemoryMB:           512,
		EphemeralStorageMB: 256,
	},
}

// TaskInput represents the client-submitted task parameters to validate.
type TaskInput struct {
	RuntimeProfile  string
	Fixture         string
	ResourceProfile string
	TimeoutSeconds  int
}

// DecisionError represents a policy or spec rejection with a stable API error code.
type DecisionError struct {
	Code    string // INVALID_TASK_SPEC or POLICY_DENIED
	Message string
}

func (e *DecisionError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Evaluate validates a task submission against the server's allow-lists and timeout ceiling.
// It returns the resolved timeoutSeconds (defaulting if 0) or a DecisionError.
func Evaluate(input TaskInput, defaultTimeout, maxTimeout int) (int, error) {
	if input.RuntimeProfile == "" {
		return 0, &DecisionError{Code: "INVALID_TASK_SPEC", Message: "runtime_profile is required"}
	}
	if !AllowedRuntimeProfiles[input.RuntimeProfile] {
		return 0, &DecisionError{
			Code:    "POLICY_DENIED",
			Message: fmt.Sprintf("runtime_profile %q is not in the allow-list", input.RuntimeProfile),
		}
	}

	if input.Fixture == "" {
		return 0, &DecisionError{Code: "INVALID_TASK_SPEC", Message: "fixture is required"}
	}
	if !AllowedFixtures[input.Fixture] {
		return 0, &DecisionError{
			Code:    "POLICY_DENIED",
			Message: fmt.Sprintf("fixture %q is not in the allow-list", input.Fixture),
		}
	}

	resourceProfile := input.ResourceProfile
	if resourceProfile == "" {
		resourceProfile = "small-v1"
	}
	if _, ok := AllowedResourceProfiles[resourceProfile]; !ok {
		return 0, &DecisionError{
			Code:    "POLICY_DENIED",
			Message: fmt.Sprintf("resource_profile %q is not in the allow-list", resourceProfile),
		}
	}

	timeout := input.TimeoutSeconds
	if timeout == 0 {
		timeout = defaultTimeout
	}
	if timeout < 1 {
		return 0, &DecisionError{Code: "INVALID_TASK_SPEC", Message: "timeout_seconds must be at least 1"}
	}
	if timeout > maxTimeout {
		return 0, &DecisionError{
			Code:    "POLICY_DENIED",
			Message: fmt.Sprintf("timeout_seconds (%d) exceeds server maximum (%d)", timeout, maxTimeout),
		}
	}

	return timeout, nil
}
