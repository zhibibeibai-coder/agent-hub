package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistStatusFileIncludesEnvironmentRefsSummary(t *testing.T) {
	statusPath := filepath.Join(t.TempDir(), "launch-status.json")
	statusStore := worker.NewWorkerLaunchStatusStore(statusPath)
	req := worker.WorkerLaunchRequest{
		ID:                "req-secret-env",
		Backend:           types.BackendSandbox,
		AgentRole:         "tester",
		ModelOverride:     "secret-model",
		SessionID:         "session-secret",
		InputCheckpointID: "ckpt-secret",
		SandboxTemplate:   "secret-template",
		Skills:            []types.SkillBinding{{Name: "secret-skill", Enabled: true}},
		MCPServers: []types.MCPServerBinding{{
			Name:    "secret-mcp",
			Command: "secret-command",
			Args:    []string{"--secret-arg"},
			Env:     map[string]string{"TOKEN": "secret-token-value"},
			Enabled: true,
		}},
	}
	if err := statusStore.RecordLaunchAttempt(context.Background(), req, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	if err := statusStore.RecordLaunchFailure(context.Background(), req, "launch-sandbox", errors.New("secret launch error")); err != nil {
		t.Fatal(err)
	}
	mystery := worker.WorkerLaunchRequest{
		ID:        "req-mystery",
		Backend:   types.BackendSandbox,
		AgentRole: "mystery",
	}
	if err := statusStore.RecordLaunchAttempt(context.Background(), mystery, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", statusPath)

	pool := worker.NewPool([]orchestrator.Worker{
		environmentTestWorker{name: "sandbox-secret-worker", backend: types.BackendSandbox},
		environmentTestWorker{name: "goroutine-secret-worker", backend: types.BackendGoroutine},
	}, worker.PoolConfig{Size: 2})
	dir := t.TempDir()
	workOrders := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	outputPath := filepath.Join(dir, "status.json")
	writeWorkOrderStatusFileWithHub(nil, workOrders, pool, outputPath)

	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	environmentRefs := status.EnvironmentRefs
	if environmentRefs == nil || !environmentRefs.PoolAvailable ||
		environmentRefs.PoolSize != 2 ||
		environmentRefs.RegisteredWorkers != 2 ||
		environmentRefs.SandboxWorkers != 1 ||
		environmentRefs.GoroutineWorkers != 1 ||
		environmentRefs.BackendCapableWorkers != 2 ||
		environmentRefs.BackendBlindWorkers != 0 ||
		environmentRefs.LaunchRecords != 2 ||
		environmentRefs.ModelBound != 1 ||
		environmentRefs.SessionBound != 1 ||
		environmentRefs.CheckpointBound != 1 ||
		environmentRefs.SandboxTemplateBound != 1 ||
		environmentRefs.SkillBound != 1 ||
		environmentRefs.MCPBound != 1 ||
		environmentRefs.FormalHarnesses != 1 ||
		environmentRefs.MissingHarnesses != 1 ||
		environmentRefs.ProvisioningController ||
		!environmentRefs.Redacted ||
		environmentRefs.Scope != "local_environment_boundary" {
		t.Fatalf("unexpected environment refs status: %#v\n%s", environmentRefs, data)
	}
	summaryJSON, err := json.Marshal(environmentRefs)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		"sandbox-secret-worker",
		"goroutine-secret-worker",
		"req-secret-env",
		"req-mystery",
		"secret-model",
		"session-secret",
		"ckpt-secret",
		"secret-template",
		"secret-skill",
		"secret-mcp",
		"secret-command",
		"--secret-arg",
		"TOKEN",
		"secret-token-value",
		"secret launch error",
		"live production fleet proven",
	} {
		if strings.Contains(string(summaryJSON), forbidden) {
			t.Fatalf("environment refs summary leaked detail %q:\n%s", forbidden, summaryJSON)
		}
	}
}
