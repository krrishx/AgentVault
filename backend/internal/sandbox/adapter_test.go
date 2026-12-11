package sandbox

import (
	"testing"

	"agentvault/backend/internal/domain"
)

func TestBuildSandboxManifest_SecurityControls(t *testing.T) {
	task := &domain.Task{
		ID:              "task_abc_123",
		RuntimeProfile:  "python-basic-v1",
		Fixture:         "hello-world",
		ResourceProfile: "small-v1",
	}

	m := BuildSandboxManifest(task, "agentvault-sandbox")
	if m["kind"] != "Sandbox" || m["apiVersion"] != "agents.x-k8s.io/v1alpha1" {
		t.Fatalf("unexpected kind/apiVersion: %v / %v", m["kind"], m["apiVersion"])
	}

	spec := m["spec"].(map[string]any)["podTemplate"].(map[string]any)["spec"].(map[string]any)
	if spec["automountServiceAccountToken"] != false {
		t.Error("automountServiceAccountToken must be false")
	}

	secCtx := spec["securityContext"].(map[string]any)
	if secCtx["runAsNonRoot"] != true {
		t.Error("runAsNonRoot must be true")
	}

	containers := spec["containers"].([]map[string]any)
	cSec := containers[0]["securityContext"].(map[string]any)
	if cSec["allowPrivilegeEscalation"] != false || cSec["readOnlyRootFilesystem"] != true {
		t.Error("container must disallow privilege escalation and use readOnlyRootFilesystem")
	}
}

func TestBoundOutput(t *testing.T) {
	out, truncated := BoundOutput("hello world", 5)
	if !truncated {
		t.Error("expected truncated=true")
	}
	if out != "hello\n...[TRUNCATED]" {
		t.Errorf("unexpected truncated output: %q", out)
	}

	out2, truncated2 := BoundOutput("hello", 10)
	if truncated2 || out2 != "hello" {
		t.Errorf("expected untruncated output, got %q (truncated=%v)", out2, truncated2)
	}
}
