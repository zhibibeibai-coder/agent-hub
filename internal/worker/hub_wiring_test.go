package worker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWireHubAndPoolWiresLocalProcessMCPManagerWhenEnabled(t *testing.T) {
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""
	cfg.MCP.EnableLocalProcess = true
	cfg.MCP.AllowedCommands = []string{"agent-hub-test-mcp"}
	cfg.MCP.StopTimeout = 1500 * time.Millisecond

	wired := WireHubAndPool(cfg, false, true)
	manager, ok := wired.Pool.mcpManager.(*LocalProcessMCPManager)
	if !ok {
		t.Fatalf("expected LocalProcessMCPManager to be wired, got %#v", wired.Pool.mcpManager)
	}
	if !manager.enabled {
		t.Fatalf("expected local process MCP manager to be enabled")
	}
	if !manager.allowedCommands["agent-hub-test-mcp"] {
		t.Fatalf("expected configured command to be allowlisted")
	}
	if manager.stopTimeout != 1500*time.Millisecond {
		t.Fatalf("expected configured stop timeout, got %v", manager.stopTimeout)
	}
}

func TestWireHubAndPoolWiresVaultBackendIntoMCPManager(t *testing.T) {
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""
	cfg.MCP.EnableLocalProcess = true
	cfg.MCP.AllowedCommands = []string{"agent-hub-test-mcp"}
	cfg.Vault.URL = "https://vault.example"
	cfg.Vault.Token = "vault-token"

	wired := WireHubAndPool(cfg, false, true)
	manager, ok := wired.Pool.mcpManager.(*LocalProcessMCPManager)
	if !ok {
		t.Fatalf("expected LocalProcessMCPManager to be wired, got %#v", wired.Pool.mcpManager)
	}
	if manager.vault == nil {
		t.Fatal("expected vault backend to be wired into MCP manager")
	}
}

func TestWireHubAndPoolLeavesMCPManagerUnconfiguredByDefault(t *testing.T) {
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""

	wired := WireHubAndPool(cfg, false, true)
	if wired.Pool.mcpManager != nil {
		t.Fatalf("expected default MCP manager to be nil/unconfigured, got %#v", wired.Pool.mcpManager)
	}
}

func TestWireHubAndPoolUsesDurableSessionStoreWhenConfigured(t *testing.T) {
	sessionPath := filepath.Join(t.TempDir(), "session-store.json")
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = sessionPath

	wired := WireHubAndPool(cfg, false, true)
	sessionID := wired.Hub.SessionStore().NewSession("coordinator", "durable wiring")
	if err := wired.Hub.SessionStore().LastPersistenceError(); err != nil {
		t.Fatalf("expected durable session autosave, got error: %v", err)
	}

	reloaded, err := session.NewDurableStore(sessionPath)
	if err != nil {
		t.Fatalf("reload durable session store: %v", err)
	}
	if got := reloaded.Current("coordinator"); got != sessionID {
		t.Fatalf("expected reloaded coordinator head %q, got %q", sessionID, got)
	}
}

func TestWireHubAndPoolUsesRemoteSessionStoreWhenConfigured(t *testing.T) {
	var saved session.PersistedState
	var auth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		switch r.Method {
		case http.MethodGet:
			http.NotFound(w, r)
		case http.MethodPut:
			if err := json.NewDecoder(r.Body).Decode(&saved); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.URL = server.URL
	cfg.Session.Token = "remote-token"

	wired := WireHubAndPool(cfg, false, true)
	sessionID := wired.Hub.SessionStore().NewSession("coordinator", "remote durable wiring")
	if err := wired.Hub.SessionStore().LastPersistenceError(); err != nil {
		t.Fatalf("expected remote session autosave, got error: %v", err)
	}
	if auth != "Bearer remote-token" {
		t.Fatalf("expected remote bearer token, got %q", auth)
	}
	if saved.Heads["coordinator"] != sessionID {
		t.Fatalf("expected remote saved coordinator head %q, got %#v", sessionID, saved.Heads)
	}
}

func TestWireHubAndPoolCreatesWorkerRosterControllerWhenConfigured(t *testing.T) {
	rosterPath := filepath.Join(t.TempDir(), "workers.json")
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""
	cfg.WorkerRoster.Path = rosterPath
	cfg.WorkerRoster.PollInterval = time.Second

	wired := WireHubAndPool(cfg, false, true)
	if wired.RosterController == nil {
		t.Fatalf("expected worker roster controller to be wired")
	}
	if wired.RosterController.path != rosterPath {
		t.Fatalf("expected roster path %q, got %q", rosterPath, wired.RosterController.path)
	}
}

func TestWireHubAndPoolPrefersWorkerRegistrationControllerWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""
	cfg.WorkerRoster.Path = filepath.Join(dir, "workers.json")
	cfg.WorkerRegistry.Path = filepath.Join(dir, "worker-registry.json")
	cfg.WorkerRegistry.PollInterval = time.Second
	cfg.WorkerRegistry.TTL = 2 * time.Second

	wired := WireHubAndPool(cfg, false, true)
	if wired.RegistrationController == nil {
		t.Fatalf("expected worker registration controller to be wired")
	}
	if wired.RosterController != nil {
		t.Fatalf("worker registry source should take precedence over static roster controller")
	}
	if wired.RegistrationController.path != cfg.WorkerRegistry.Path {
		t.Fatalf("expected registry path %q, got %q", cfg.WorkerRegistry.Path, wired.RegistrationController.path)
	}
}

func TestWireHubAndPoolWiresWorkerLaunchRequestStoreWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	statusPath := filepath.Join(dir, "launch-status.json")
	registryPath := filepath.Join(dir, "worker-registry.json")
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 1
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""
	cfg.WorkerRegistry.Path = registryPath
	cfg.WorkerLaunch.RequestPath = requestPath
	cfg.WorkerLaunch.StatusPath = statusPath
	cfg.WorkerLaunch.WaitTimeout = 250 * time.Millisecond

	wired := WireHubAndPool(cfg, false, true)
	store, ok := wired.Pool.launchRequests.(*JSONLWorkerLaunchRequestStore)
	if !ok || store == nil {
		t.Fatalf("expected JSONL worker launch request store, got %#v", wired.Pool.launchRequests)
	}
	if store.path != requestPath {
		t.Fatalf("expected launch request path %q, got %q", requestPath, store.path)
	}
	if wired.Pool.launchWait != 250*time.Millisecond {
		t.Fatalf("expected launch wait timeout wired into pool, got %v", wired.Pool.launchWait)
	}
	if wired.LaunchController == nil || wired.LaunchController.status == nil {
		t.Fatalf("expected launch controller with status store to be wired")
	}
}

func TestWireHubAndPoolLaunchControllerFeedsRegistryPool(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 0
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""
	cfg.WorkerRegistry.Path = filepath.Join(dir, "worker-registry.json")
	cfg.WorkerRegistry.PollInterval = time.Second
	cfg.WorkerRegistry.TTL = time.Minute
	cfg.WorkerLaunch.RequestPath = requestPath
	cfg.WorkerLaunch.StatusPath = filepath.Join(dir, "launch-status.json")

	wired := WireHubAndPool(cfg, false, true)
	if wired.LaunchController == nil || wired.RegistrationController == nil {
		t.Fatalf("expected launch and registration controllers to be wired")
	}
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-wire", NodeID: "code", Backend: types.BackendGoroutine}); err != nil {
		t.Fatal(err)
	}
	if err := wired.LaunchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	if err := wired.RegistrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("registration refresh: %v", err)
	}

	if !wired.Pool.SupportsBackend(types.BackendGoroutine) {
		t.Fatalf("expected registry heartbeat launcher to add a runnable goroutine worker")
	}
}

func TestWireHubAndPoolLaunchControllerQueuesWorkerProcessWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	queuePath := filepath.Join(dir, "worker-process-tasks.json")
	statusPath := filepath.Join(dir, "worker-process-status.json")
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 0
	cfg.Hub.PoolSize = 1
	cfg.Session.Path = ""
	cfg.WorkerRegistry.Path = filepath.Join(dir, "worker-registry.json")
	cfg.WorkerLaunch.RequestPath = requestPath
	cfg.WorkerLaunch.StatusPath = filepath.Join(dir, "launch-status.json")
	cfg.WorkerProcess.QueuePath = queuePath
	cfg.WorkerProcess.StatusPath = statusPath

	wired := WireHubAndPool(cfg, false, true)
	req := WorkerLaunchRequest{
		ID:                   "req-worker-process-wire",
		Reason:               "worker process wiring",
		TaskID:               "task-worker-process-wire",
		NodeID:               "code",
		Backend:              types.BackendGoroutine,
		AgentRole:            "coder",
		SessionID:            "session-wire",
		InputCheckpointID:    "ckpt-wire",
		WorkspaceSnapshotRef: "file:/snapshots/session-wire",
		CreatedAt:            time.Now().UTC(),
	}
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}

	if err := wired.LaunchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	records, err := NewFileWorkerProcessQueue(queuePath).Records(context.Background())
	if err != nil {
		t.Fatalf("read worker process queue: %v", err)
	}
	if len(records) != 1 || records[0].State != WorkerProcessTaskPending || records[0].Spec.InputSessionID != "session-wire" {
		t.Fatalf("expected pending worker process task with session ref, got %#v", records)
	}
	registration := readRegistryDoc(t, cfg.WorkerRegistry.Path).Workers[0]
	if registration.ContractVersion != WorkerProcessContractV1 || registration.Readiness != "ready" ||
		registration.LaunchRequestID != req.ID || registration.Provisioner != "worker-process" {
		t.Fatalf("expected worker-process registry registration, got %#v", registration)
	}
	status := readDaemonStatus(t, statusPath)
	if status.WorkerName != launchWorkerName(req) || status.Readiness != "ready" {
		t.Fatalf("expected worker-process daemon status, got %#v", status)
	}
}

func TestWireHubAndPoolLaunchControllerFailsClosedForUnavailableSandbox(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	cfg := config.DefaultHubConfig()
	cfg.Hub.WorkerCount = 0
	cfg.Hub.PoolSize = 1
	cfg.Hub.BackendPolicy = "sandbox_first"
	cfg.Session.Path = ""
	cfg.CubeSandbox.APIURL = "http://127.0.0.1:1"
	cfg.CubeSandbox.TemplateID = "tpl"
	cfg.WorkerRegistry.Path = filepath.Join(dir, "worker-registry.json")
	cfg.WorkerLaunch.RequestPath = requestPath
	cfg.WorkerLaunch.StatusPath = filepath.Join(dir, "launch-status.json")

	wired := WireHubAndPool(cfg, false, false)
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-sandbox", NodeID: "sandbox", Backend: types.BackendSandbox}); err != nil {
		t.Fatal(err)
	}

	if err := wired.LaunchController.Refresh(context.Background()); err == nil {
		t.Fatal("expected unavailable sandbox launch probe to fail")
	}
	if _, err := os.Stat(cfg.WorkerRegistry.Path); !os.IsNotExist(err) {
		t.Fatalf("sandbox launch failure must not write registry heartbeat, stat=%v", err)
	}
	if wired.Pool.hasRunnableWorkerForBackend(types.BackendSandbox) {
		t.Fatalf("unavailable sandbox launch must not add a runnable sandbox worker")
	}
}

func TestSelectMCPManagerUsesSandboxManagerForSandboxBackend(t *testing.T) {
	cfg := config.DefaultHubConfig()
	cfg.Session.Path = ""
	cfg.MCP.EnableLocalProcess = true
	cfg.MCP.AllowedCommands = []string{"sandbox-mcp"}
	cfg.MCP.StopTimeout = 1500 * time.Millisecond

	manager, ok := selectMCPManager(cfg.MCP, cfg.Vault, types.BackendSandbox).(*SandboxProcessMCPManager)
	if !ok {
		t.Fatalf("expected SandboxProcessMCPManager for sandbox backend, got %#v", manager)
	}
	if !manager.enabled {
		t.Fatalf("expected sandbox MCP manager to be enabled")
	}
	if !manager.allowedCommands["sandbox-mcp"] {
		t.Fatalf("expected configured command to be allowlisted")
	}
	if manager.stopTimeout != 1500*time.Millisecond {
		t.Fatalf("expected configured stop timeout, got %v", manager.stopTimeout)
	}

	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		Servers: []types.MCPServerBinding{
			{Name: "sandbox-stdio", Transport: "stdio", Command: "sandbox-mcp", Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 || contexts[0].Available || contexts[0].Error != "sandbox MCP process launcher unavailable" {
		t.Fatalf("expected sandbox backend to avoid host MCP launch without a sandbox launcher, got %#v", contexts)
	}
}
