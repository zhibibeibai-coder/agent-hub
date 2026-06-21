package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistEnvironmentsShowsWorkerPoolAndLaunchLifecycle(t *testing.T) {
	dir := t.TempDir()
	statusPath := filepath.Join(dir, "launch-status.json")
	status := worker.NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time {
		return time.Unix(20, 0)
	})
	req := worker.WorkerLaunchRequest{
		ID:                "req-env",
		Backend:           types.BackendSandbox,
		AgentRole:         "tester",
		ModelOverride:     "lean-model",
		SessionID:         "session-7",
		InputCheckpointID: "ckpt-9",
		SandboxTemplate:   "cube-template",
		Skills:            []types.SkillBinding{{Name: "tdd", Enabled: true}},
		MCPServers: []types.MCPServerBinding{{
			Name:    "repo",
			Command: "secret-command",
			Env:     map[string]string{"TOKEN": "secret-token-value"},
			Enabled: true,
		}},
		CreatedAt: time.Unix(10, 0),
	}
	if err := status.RecordLaunchAttempt(context.Background(), req, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	if err := status.RecordLaunchFailure(context.Background(), req, "launch-sandbox", errors.New("cube\nunavailable | retry later")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", statusPath)

	pool := worker.NewPool([]orchestrator.Worker{
		environmentTestWorker{name: "sandbox-a", backend: types.BackendSandbox},
		environmentTestWorker{name: "goroutine-b", backend: types.BackendGoroutine},
	}, worker.PoolConfig{Size: 2})
	shell := &receptionistShell{pool: pool}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/environments") {
			t.Fatal("expected /environments to be handled")
		}
	})
	for _, want := range []string{
		"Worker execution environments",
		"pool_size=2",
		"total_dispatched=0",
		"worker=sandbox-a",
		"environments=sandbox",
		"backends=sandbox",
		"worker=goroutine-b",
		"environments=goroutine",
		"Worker launch lifecycle (1)",
		"request=req-env",
		"state=failed",
		"backend=sandbox",
		"role=tester",
		"harness=test",
		"capabilities=read_fs,execute_commands",
		"model=lean-model",
		"session=session-7",
		"input_checkpoint=ckpt-9",
		"sandbox_template=cube-template",
		"skills=1",
		"mcp_servers=1",
		"last_error=cube unavailable / retry later",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("environment output missing %q:\n%s", want, out)
		}
	}
	for _, forbidden := range []string{"secret-command", "secret-token-value", "TOKEN"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("environment output leaked MCP secret-bearing detail %q:\n%s", forbidden, out)
		}
	}
}

func TestReceptionistEnvironmentsExplainsUnavailablePool(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	shell := &receptionistShell{}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/environments") {
			t.Fatal("expected /environments to be handled")
		}
	})
	if !strings.Contains(out, "Worker environment pool is not available") {
		t.Fatalf("missing pool should be clear:\n%s", out)
	}
}

func TestReceptionistEnvironmentsShowsMissingHarnessForUnknownLaunchRole(t *testing.T) {
	statusPath := filepath.Join(t.TempDir(), "launch-status.json")
	status := worker.NewWorkerLaunchStatusStore(statusPath)
	req := worker.WorkerLaunchRequest{
		ID:        "req-mystery",
		Backend:   types.BackendSandbox,
		AgentRole: "mystery",
	}
	if err := status.RecordLaunchAttempt(context.Background(), req, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", statusPath)

	out := captureStdout(t, func() {
		if !(&receptionistShell{}).handleBuiltIn("/environments") {
			t.Fatal("expected /environments to be handled")
		}
	})
	for _, want := range []string{
		"request=req-mystery",
		"role=mystery",
		"harness=missing",
		"capabilities=none",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("environment output missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistHelpShowsEnvironmentsCommand(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/environments") {
		t.Fatalf("help should advertise /environments:\n%s", shell.renderHelp())
	}
}

type environmentTestWorker struct {
	name    string
	backend types.BackendType
}

func (w environmentTestWorker) Name() string { return w.name }

func (w environmentTestWorker) Execute(context.Context, types.ExecutionSpec) (types.Result, error) {
	return types.Result{}, nil
}

func (w environmentTestWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == w.backend
}
