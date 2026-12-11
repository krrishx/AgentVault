package sandbox

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"agentvault/backend/internal/domain"
	"agentvault/backend/internal/policy"
)

// Observation represents the observed state of a running or completed sandbox.
type Observation struct {
	Ready     bool
	Completed bool
	ExitCode  int
	Output    string
	Truncated bool
	Reason    string
}

// Adapter defines the narrow boundary between the Control Plane and Kubernetes Agent Sandbox.
type Adapter interface {
	Provision(ctx context.Context, task *domain.Task) (*domain.SandboxRef, error)
	Observe(ctx context.Context, ref *domain.SandboxRef, maxOutputBytes int) (*Observation, error)
	Cleanup(ctx context.Context, ref *domain.SandboxRef) error
}

// K8sAdapter talks to the Kubernetes API for agents.x-k8s.io/v1alpha1 Sandbox resources.
// It uses in-cluster ServiceAccount credentials when running inside Kubernetes, or
// KUBE_API_URL (e.g., kubectl proxy) for local development.
type K8sAdapter struct {
	baseURL    string
	token      string
	httpClient *http.Client
	namespace  string
}

// NewK8sAdapter initializes a Kubernetes API adapter.
// If neither in-cluster env nor KUBE_API_URL is configured, calls will fail closed with a clear error.
func NewK8sAdapter(namespace string) *K8sAdapter {
	baseURL := strings.TrimRight(os.Getenv("KUBE_API_URL"), "/")
	var token string
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}

	if baseURL == "" {
		host := os.Getenv("KUBERNETES_SERVICE_HOST")
		port := os.Getenv("KUBERNETES_SERVICE_PORT")
		if host != "" && port != "" {
			baseURL = fmt.Sprintf("https://%s:%s", host, port)
			if tokBytes, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/token"); err == nil {
				token = strings.TrimSpace(string(tokBytes))
			}
			if caBytes, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/ca.crt"); err == nil {
				pool := x509.NewCertPool()
				if pool.AppendCertsFromPEM(caBytes) {
					tlsConfig.RootCAs = pool
				}
			}
		}
	}

	return &K8sAdapter{
		baseURL:   baseURL,
		token:     token,
		namespace: namespace,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
		},
	}
}

// BuildSandboxManifest constructs a restricted, non-root agents.x-k8s.io/v1alpha1 Sandbox payload.
// Clients never supply raw PodSpecs; all security controls are enforced server-side.
func BuildSandboxManifest(task *domain.Task, namespace string) map[string]any {
	limits, ok := policy.AllowedResourceProfiles[task.ResourceProfile]
	if !ok {
		limits = policy.AllowedResourceProfiles["small-v1"]
	}

	image := "python:3.12-alpine"
	cmd := []string{"python3", "-c", "print('AgentVault hello-world fixture executed')"}
	switch task.Fixture {
	case "unit-test":
		cmd = []string{"python3", "-c", "assert 1 + 1 == 2; print('unit-test fixture passed')"}
	case "security-probe":
		cmd = []string{"sh", "-c", "id; ls /var/run/secrets/kubernetes.io/serviceaccount 2>&1 || true"}
	}
	if task.RuntimeProfile == "bash-restricted-v1" {
		image = "alpine:3.21"
		cmd = []string{"sh", "-c", "echo 'bash-restricted-v1 fixture executed'"}
	}

	name := "av-" + strings.ReplaceAll(strings.ToLower(task.ID), "_", "-")
	if len(name) > 50 {
		name = name[:50]
	}

	return map[string]any{
		"apiVersion": "agents.x-k8s.io/v1alpha1",
		"kind":       "Sandbox",
		"metadata": map[string]any{
			"name":      name,
			"namespace": namespace,
			"labels": map[string]string{
				"app.kubernetes.io/managed-by": "agentvault",
				"agentvault.io/task-id":        task.ID,
			},
		},
		"spec": map[string]any{
			"podTemplate": map[string]any{
				"spec": map[string]any{
					"automountServiceAccountToken": false,
					"restartPolicy":                "Never",
					"securityContext": map[string]any{
						"runAsNonRoot": true,
						"runAsUser":    10001,
						"seccompProfile": map[string]any{
							"type": "RuntimeDefault",
						},
					},
					"containers": []map[string]any{
						{
							"name":    "runner",
							"image":   image,
							"command": cmd,
							"securityContext": map[string]any{
								"allowPrivilegeEscalation": false,
								"readOnlyRootFilesystem":   true,
								"capabilities": map[string]any{
									"drop": []string{"ALL"},
								},
							},
							"resources": map[string]any{
								"requests": map[string]string{
									"cpu":               fmt.Sprintf("%dm", limits.CPUMillicores),
									"memory":            fmt.Sprintf("%dMi", limits.MemoryMB),
									"ephemeral-storage": fmt.Sprintf("%dMi", limits.EphemeralStorageMB),
								},
								"limits": map[string]string{
									"cpu":               fmt.Sprintf("%dm", limits.CPUMillicores),
									"memory":            fmt.Sprintf("%dMi", limits.MemoryMB),
									"ephemeral-storage": fmt.Sprintf("%dMi", limits.EphemeralStorageMB),
								},
							},
						},
					},
				},
			},
		},
	}
}

func (k *K8sAdapter) Provision(ctx context.Context, task *domain.Task) (*domain.SandboxRef, error) {
	if k.baseURL == "" {
		return nil, errors.New("kubernetes API not configured (set KUBE_API_URL or run in-cluster)")
	}

	manifest := BuildSandboxManifest(task, k.namespace)
	body, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/apis/agents.x-k8s.io/v1alpha1/namespaces/%s/sandboxes", k.baseURL, k.namespace)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if k.token != "" {
		req.Header.Set("Authorization", "Bearer "+k.token)
	}

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kubernetes sandbox create request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("kubernetes rejected sandbox creation (%d): %s", resp.StatusCode, string(respBody))
	}

	meta := manifest["metadata"].(map[string]any)
	now := time.Now().UTC()
	return &domain.SandboxRef{
		ID:            "sbx_" + task.ID,
		TaskID:        task.ID,
		Namespace:     k.namespace,
		SandboxRef:    meta["name"].(string),
		RuntimeClass:  "runc",
		CleanupStatus: "pending",
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (k *K8sAdapter) Observe(ctx context.Context, ref *domain.SandboxRef, maxOutputBytes int) (*Observation, error) {
	if k.baseURL == "" {
		return nil, errors.New("kubernetes API not configured")
	}

	url := fmt.Sprintf("%s/apis/agents.x-k8s.io/v1alpha1/namespaces/%s/sandboxes/%s", k.baseURL, ref.Namespace, ref.SandboxRef)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if k.token != "" {
		req.Header.Set("Authorization", "Bearer "+k.token)
	}

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("sandbox resource not found")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("kubernetes observe failed with status %d", resp.StatusCode)
	}

	var raw struct {
		Status struct {
			Conditions []struct {
				Type    string `json:"type"`
				Status  string `json:"status"`
				Reason  string `json:"reason"`
				Message string `json:"message"`
			} `json:"conditions"`
		} `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	obs := &Observation{}
	for _, c := range raw.Status.Conditions {
		if c.Type == "Ready" && c.Status == "True" {
			obs.Ready = true
		}
		if c.Type == "Completed" || (c.Type == "Ready" && c.Reason == "SandboxCompleted") {
			obs.Completed = true
			obs.ExitCode = 0
			obs.Reason = c.Message
		}
	}

	obs.Output, obs.Truncated = BoundOutput(obs.Output, maxOutputBytes)
	return obs, nil
}

func (k *K8sAdapter) Cleanup(ctx context.Context, ref *domain.SandboxRef) error {
	if k.baseURL == "" {
		return errors.New("kubernetes API not configured")
	}

	url := fmt.Sprintf("%s/apis/agents.x-k8s.io/v1alpha1/namespaces/%s/sandboxes/%s", k.baseURL, ref.Namespace, ref.SandboxRef)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	if k.token != "" {
		req.Header.Set("Authorization", "Bearer "+k.token)
	}

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("unexpected delete status: %d", resp.StatusCode)
	}

	// Verify absence with bounded retries (never treat delete-request as cleaned)
	for attempt := 0; attempt < 5; attempt++ {
		checkReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		if k.token != "" {
			checkReq.Header.Set("Authorization", "Bearer "+k.token)
		}
		checkResp, err := k.httpClient.Do(checkReq)
		if err != nil {
			return err
		}
		checkResp.Body.Close()
		if checkResp.StatusCode == http.StatusNotFound {
			return nil // Confirmed absent
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}

	return errors.New("sandbox resource still present after cleanup retry budget")
}

// BoundOutput truncates output to maxBytes and flags whether truncation occurred.
func BoundOutput(raw string, maxBytes int) (string, bool) {
	if maxBytes <= 0 || len(raw) <= maxBytes {
		return raw, false
	}
	return raw[:maxBytes] + "\n...[TRUNCATED]", true
}
