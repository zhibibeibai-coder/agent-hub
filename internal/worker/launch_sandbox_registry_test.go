package worker

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestSandboxRegistryLauncherRequiresHealthyProbeBeforeRegistryHeartbeat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	now := time.Date(2026, 6, 9, 14, 0, 0, 0, time.UTC)
	launcher := NewSandboxRegistryLauncher(path, sandboxProbe{}).WithClock(func() time.Time {
		return now
	})

	if err := launcher.LaunchWorker(context.Background(), WorkerLaunchRequest{ID: "req-sandbox", NodeID: "sandbox_node", Backend: types.BackendSandbox}); err != nil {
		t.Fatalf("LaunchWorker returned error: %v", err)
	}
	doc := readRegistryDoc(t, path)
	if len(doc.Workers) != 1 || doc.Workers[0].Type != "sandbox" || doc.Workers[0].Name != "launch-sandbox_node-sandbox-req-sandbox" {
		t.Fatalf("expected sandbox registry heartbeat, got %#v", doc.Workers)
	}
	if doc.Workers[0].LastHeartbeat != now.Format(time.RFC3339) {
		t.Fatalf("expected heartbeat clock to be used, got %q", doc.Workers[0].LastHeartbeat)
	}
}

func TestSandboxRegistryLauncherProvisionsSandboxBeforeHeartbeat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	now := time.Date(2026, 6, 9, 14, 0, 0, 0, time.UTC)
	probe := &sandboxProvisionProbe{sandboxID: "sandbox-live-1"}
	launcher := NewSandboxRegistryLauncher(path, probe).WithClock(func() time.Time {
		return now
	})

	err := launcher.LaunchWorker(context.Background(), WorkerLaunchRequest{
		ID:              "req-sandbox",
		NodeID:          "sandbox_node",
		Backend:         types.BackendSandbox,
		SandboxTemplate: "tpl-live",
	})

	if err != nil {
		t.Fatalf("LaunchWorker returned error: %v", err)
	}
	if probe.healthChecks != 0 || probe.provisions != 1 {
		t.Fatalf("expected provision path instead of health-only path, health=%d provisions=%d", probe.healthChecks, probe.provisions)
	}
	doc := readRegistryDoc(t, path)
	got := doc.Workers[0]
	if got.Name != "launch-sandbox_node-sandbox-req-sandbox" || got.Type != "sandbox" {
		t.Fatalf("expected sandbox registration, got %#v", got)
	}
	if got.LaunchRequestID != "req-sandbox" || got.Provisioner != "cubesandbox" ||
		got.ProvisionedAt != now.Format(time.RFC3339) || got.LastSandboxID != "sandbox-live-1" ||
		got.SandboxTemplate != "tpl-live" || got.ContractVersion != WorkerProcessContractV1 ||
		got.Health != "healthy" || got.Readiness != "ready" {
		t.Fatalf("expected provisioning metadata, got %#v", got)
	}
}

func TestSandboxRegistryLauncherProvisionFailureDoesNotWriteHeartbeat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	launcher := NewSandboxRegistryLauncher(path, &sandboxProvisionProbe{err: errors.New("no more resource")})

	err := launcher.LaunchWorker(context.Background(), WorkerLaunchRequest{ID: "req-sandbox", Backend: types.BackendSandbox})

	if err == nil || !strings.Contains(err.Error(), "sandbox provision failed") {
		t.Fatalf("expected provision failure, got %v", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("provision failure must not write registry heartbeat, stat=%v", statErr)
	}
}

func TestSandboxRegistryLauncherFailsClosedWhenProbeFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	launcher := NewSandboxRegistryLauncher(path, sandboxProbe{err: errors.New("cube unavailable")})

	err := launcher.LaunchWorker(context.Background(), WorkerLaunchRequest{ID: "req-sandbox", Backend: types.BackendSandbox})

	if err == nil || !strings.Contains(err.Error(), "sandbox launch probe failed") {
		t.Fatalf("expected probe failure, got %v", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("probe failure must not write registry heartbeat, stat=%v", statErr)
	}
}

func TestSandboxLaunchFailureIsRetriedAndDoesNotPollutePool(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch.jsonl")
	statusPath := filepath.Join(dir, "status.json")
	registryPath := filepath.Join(dir, "registry.json")
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-sandbox", Backend: types.BackendSandbox, NodeID: "sandbox"}); err != nil {
		t.Fatal(err)
	}
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{BackendPolicy: "sandbox_first", SandboxAPIURL: "http://127.0.0.1:1", SandboxTplID: "tpl"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	launcher := NewSandboxRegistryLauncher(registryPath, sandboxProbe{err: errors.New("cube unavailable")})
	controller := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatus(statusPath))

	if err := controller.Refresh(context.Background()); err == nil {
		t.Fatal("expected sandbox launch failure")
	}
	if err := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{Path: registryPath}).Refresh(context.Background()); err == nil {
		t.Fatal("missing registry should not apply workers")
	}
	if len(pool.Workers()) != 0 {
		t.Fatalf("failed sandbox launch must not register workers, got %#v", pool.Workers())
	}
	recovered := &recordingWorkerLauncher{}
	restarted := NewWorkerLaunchController(requestPath, 0, recovered, WithWorkerLaunchStatus(statusPath))
	if err := restarted.Refresh(context.Background()); err != nil {
		t.Fatalf("failed sandbox request should retry after restart: %v", err)
	}
	if len(recovered.requests) != 1 || recovered.requests[0].ID != "req-sandbox" {
		t.Fatalf("expected retry of unprocessed request, got %#v", recovered.requests)
	}
}

func TestSandboxLaunchHeartbeatCanFeedRegistrationPool(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch.jsonl")
	registryPath := filepath.Join(dir, "registry.json")
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-sandbox", Backend: types.BackendSandbox, NodeID: "sandbox"}); err != nil {
		t.Fatal(err)
	}
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{BackendPolicy: "sandbox_first", SandboxAPIURL: "http://127.0.0.1:1", SandboxTplID: "tpl"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	launcher := NewSandboxRegistryLauncher(registryPath, sandboxProbe{})
	launchController := NewWorkerLaunchController(requestPath, 0, launcher)
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  time.Minute,
	})

	if err := launchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	if err := registrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("registration refresh: %v", err)
	}
	workers := pool.Workers()
	if len(workers) != 1 || !pool.hasRunnableWorkerForBackend(types.BackendSandbox) {
		t.Fatalf("expected sandbox worker from registry heartbeat, workers=%#v", workers)
	}
}

func readRegistryDoc(t *testing.T, path string) fileWorkerRegistry {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc fileWorkerRegistry
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

type sandboxProbe struct {
	err error
}

func (p sandboxProbe) HealthCheck(context.Context) error { return p.err }

type sandboxProvisionProbe struct {
	sandboxID    string
	err          error
	healthChecks int
	provisions   int
}

func (p *sandboxProvisionProbe) HealthCheck(context.Context) error {
	p.healthChecks++
	return p.err
}

func (p *sandboxProvisionProbe) ProvisionSandboxWorker(context.Context) (SandboxProvisionEvidence, error) {
	p.provisions++
	if p.err != nil {
		return SandboxProvisionEvidence{}, p.err
	}
	return SandboxProvisionEvidence{SandboxID: p.sandboxID}, nil
}
