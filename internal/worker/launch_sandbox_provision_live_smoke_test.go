package worker

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestLiveCubeSandboxLaunchRequestProvisionsBeforeRegistryHeartbeat(t *testing.T) {
	cfg := loadLiveCubeSandboxSmokeConfig(t, "AGENT_HUB_RUN_CUBESANDBOX_PROVISION_SMOKE")
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch.jsonl")
	registryPath := filepath.Join(dir, "registry.json")
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{
		ID:              "req-live-sandbox-provision",
		Backend:         types.BackendSandbox,
		NodeID:          "sandbox_provision",
		SandboxTemplate: cfg.templateID,
	}); err != nil {
		t.Fatal(err)
	}

	llmClient := llm.NewClient(llm.Config{})
	provisioner := NewSandboxWorker("sandbox-provisioner", llmClient, cfg.sandboxConfig())
	launcher := NewSandboxRegistryLauncher(registryPath, provisioner)
	launchController := NewWorkerLaunchController(requestPath, 0, launcher)
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	registry := NewRegistry(llmClient, RegistryConfig{
		BackendPolicy: "sandbox_first",
		SandboxAPIURL: cfg.apiURL,
		SandboxAPIKey: cfg.apiKey,
		SandboxTplID:  cfg.templateID,
	})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  time.Minute,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := launchController.Refresh(ctx); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	stats := provisioner.FactoryStats()
	t.Logf("%s factory stats: %#v", provisioner.Name(), stats)
	if int64Stat(stats, "created") != 1 || int64Stat(stats, "destroyed") != 1 || int64Stat(stats, "active") != 0 {
		t.Fatalf("expected live provision create/destroy stats, got %#v", stats)
	}
	doc := readRegistryDoc(t, registryPath)
	if len(doc.Workers) != 1 {
		t.Fatalf("expected one live sandbox registration, got %#v", doc.Workers)
	}
	registration := doc.Workers[0]
	if registration.Type != "sandbox" || registration.LaunchRequestID != "req-live-sandbox-provision" ||
		registration.Provisioner != "cubesandbox" || registration.LastSandboxID == "" ||
		registration.SandboxTemplate != cfg.templateID {
		t.Fatalf("expected live provisioning metadata, got %#v", registration)
	}
	if err := registrationController.Refresh(ctx); err != nil {
		t.Fatalf("registration refresh: %v", err)
	}
	if !pool.hasRunnableWorkerForBackend(types.BackendSandbox) {
		t.Fatalf("expected live provisioned registry heartbeat to feed sandbox worker pool, workers=%#v", pool.Workers())
	}
	t.Logf("live provision registry admitted worker=%s sandbox_id=%s launch_request=%s", registration.Name, registration.LastSandboxID, registration.LaunchRequestID)
}
