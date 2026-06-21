package config

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfigPathsArePortable(t *testing.T) {
	t.Setenv("MEMORY_STORE_DIR", "")
	t.Setenv("SESSION_STORE_PATH", "")
	t.Setenv("RECEPTIONIST_STATE_PATH", "")
	cfg := DefaultHubConfig()
	for _, path := range []string{
		cfg.Memory.Dir,
		cfg.Session.Path,
		cfg.RunLedger.Path,
		DefaultReceptionistStatePath,
		SessionStorePathFromEnv(),
		ReceptionistStatePathFromEnv(),
	} {
		if strings.Contains(path, `E:\claude skill`) {
			t.Fatalf("default path must not contain a personal machine root: %q", path)
		}
		if filepath.IsAbs(path) {
			t.Fatalf("default path should be repo-relative or env-provided, got absolute path %q", path)
		}
	}
}

func TestMemoryStoreDirFromEnvMovesDefaultStatePaths(t *testing.T) {
	t.Setenv("MEMORY_STORE_DIR", filepath.Join("tmp", "agent-hub-memory"))
	t.Setenv("MIMO_API_KEY", "test-key")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}
	wantDir := filepath.Join("tmp", "agent-hub-memory")
	if cfg.Memory.Dir != wantDir {
		t.Fatalf("expected memory dir from env, got %q", cfg.Memory.Dir)
	}
	if cfg.Session.Path != filepath.Join(wantDir, "session-tree.json") {
		t.Fatalf("expected session path under memory dir, got %q", cfg.Session.Path)
	}
	if cfg.RunLedger.Path != filepath.Join(wantDir, "node-run-ledger.json") {
		t.Fatalf("expected node run ledger path under memory dir, got %q", cfg.RunLedger.Path)
	}
	if ReceptionistStatePathFromEnv() != filepath.Join(wantDir, "receptionist-state.json") {
		t.Fatalf("expected receptionist state path under memory dir, got %q", ReceptionistStatePathFromEnv())
	}
}

func TestExplicitStatePathsOverrideMemoryStoreDir(t *testing.T) {
	t.Setenv("MEMORY_STORE_DIR", "memory-a")
	t.Setenv("SESSION_STORE_PATH", "sessions/custom.json")
	t.Setenv("NODE_RUN_LEDGER_PATH", "runs/custom.json")
	t.Setenv("RECEPTIONIST_STATE_PATH", "desk/custom.json")
	t.Setenv("MIMO_API_KEY", "test-key")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}
	if cfg.Session.Path != "sessions/custom.json" {
		t.Fatalf("expected explicit session path, got %q", cfg.Session.Path)
	}
	if cfg.RunLedger.Path != "runs/custom.json" {
		t.Fatalf("expected explicit ledger path, got %q", cfg.RunLedger.Path)
	}
	if ReceptionistStatePathFromEnv() != "desk/custom.json" {
		t.Fatalf("expected explicit receptionist state path, got %q", ReceptionistStatePathFromEnv())
	}
}

func TestSessionStoreRemoteEnvOverrides(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "test-key")
	t.Setenv("SESSION_STORE_URL", "https://session-store.example/state")
	t.Setenv("SESSION_STORE_TOKEN", "session-token")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}
	if cfg.Session.URL != "https://session-store.example/state" {
		t.Fatalf("expected remote session url from env, got %q", cfg.Session.URL)
	}
	if cfg.Session.Token != "session-token" {
		t.Fatalf("expected remote session token from env")
	}
}

func TestVaultRemoteEnvOverrides(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "test-key")
	t.Setenv("VAULT_URL", "https://vault.example")
	t.Setenv("VAULT_TOKEN", "vault-token")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}
	if cfg.Vault.URL != "https://vault.example" {
		t.Fatalf("expected vault url from env, got %q", cfg.Vault.URL)
	}
	if cfg.Vault.Token != "vault-token" {
		t.Fatalf("expected vault token from env")
	}
}

func TestWorkerProcessEnvOverrides(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "test-key")
	t.Setenv("WORKER_PROCESS_QUEUE_PATH", "memory-stores/worker-process-tasks.json")
	t.Setenv("WORKER_PROCESS_STATUS_PATH", "memory-stores/worker-process-status.json")
	t.Setenv("WORKER_PROCESS_AUTO_DAEMON", "1")
	t.Setenv("WORKER_PROCESS_CLAIM_TIMEOUT", "2m")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}
	if cfg.WorkerProcess.QueuePath != "memory-stores/worker-process-tasks.json" {
		t.Fatalf("expected worker process queue path from env, got %q", cfg.WorkerProcess.QueuePath)
	}
	if cfg.WorkerProcess.StatusPath != "memory-stores/worker-process-status.json" {
		t.Fatalf("expected worker process status path from env, got %q", cfg.WorkerProcess.StatusPath)
	}
	if !cfg.WorkerProcess.AutoDaemon {
		t.Fatal("expected worker process auto daemon from env")
	}
	if cfg.WorkerProcess.ClaimTimeout != 2*time.Minute {
		t.Fatalf("expected worker process claim timeout from env, got %v", cfg.WorkerProcess.ClaimTimeout)
	}
}

func TestLoadFromEnvReadsWorkerRosterSettings(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "test-key")
	t.Setenv("WORKER_ROSTER_PATH", "memory-stores/workers.json")
	t.Setenv("WORKER_ROSTER_POLL", "250ms")
	t.Setenv("WORKER_REGISTRY_PATH", "memory-stores/worker-registry.json")
	t.Setenv("WORKER_REGISTRY_POLL", "300ms")
	t.Setenv("WORKER_REGISTRY_TTL", "2s")
	t.Setenv("WORKER_LAUNCH_REQUEST_PATH", "memory-stores/worker-launch-requests.jsonl")
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "memory-stores/worker-launch-status.json")
	t.Setenv("WORKER_LAUNCH_WAIT", "750ms")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv returned error: %v", err)
	}
	if cfg.WorkerRoster.Path != "memory-stores/workers.json" {
		t.Fatalf("expected worker roster path from env, got %q", cfg.WorkerRoster.Path)
	}
	if cfg.WorkerRoster.PollInterval != 250*time.Millisecond {
		t.Fatalf("expected worker roster poll from env, got %v", cfg.WorkerRoster.PollInterval)
	}
	if cfg.WorkerRegistry.Path != "memory-stores/worker-registry.json" {
		t.Fatalf("expected worker registry path from env, got %q", cfg.WorkerRegistry.Path)
	}
	if cfg.WorkerRegistry.PollInterval != 300*time.Millisecond {
		t.Fatalf("expected worker registry poll from env, got %v", cfg.WorkerRegistry.PollInterval)
	}
	if cfg.WorkerRegistry.TTL != 2*time.Second {
		t.Fatalf("expected worker registry ttl from env, got %v", cfg.WorkerRegistry.TTL)
	}
	if cfg.WorkerLaunch.RequestPath != "memory-stores/worker-launch-requests.jsonl" {
		t.Fatalf("expected worker launch request path from env, got %q", cfg.WorkerLaunch.RequestPath)
	}
	if cfg.WorkerLaunch.StatusPath != "memory-stores/worker-launch-status.json" {
		t.Fatalf("expected worker launch status path from env, got %q", cfg.WorkerLaunch.StatusPath)
	}
	if cfg.WorkerLaunch.WaitTimeout != 750*time.Millisecond {
		t.Fatalf("expected worker launch wait timeout from env, got %v", cfg.WorkerLaunch.WaitTimeout)
	}
}
