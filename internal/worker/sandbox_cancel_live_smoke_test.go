package worker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionist "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker(t *testing.T) {
	cfg := loadLiveCubeSandboxSmokeConfig(t, "AGENT_HUB_RUN_CUBESANDBOX_CANCEL_SMOKE")
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}
	restoreCwd := chdirForTest(t, workspace)
	defer restoreCwd()

	started := make(chan liveSandboxCancelStart, 1)
	sandboxWorker := NewSandboxWorker("sandbox-live-cancel", llm.NewClient(llm.Config{}), cfg.sandboxConfig())
	healthCtx, cancelHealth := context.WithTimeout(context.Background(), 15*time.Second)
	if err := sandboxWorker.HealthCheck(healthCtx); err != nil {
		cancelHealth()
		t.Fatalf("CubeSandbox health check failed: %v", err)
	}
	cancelHealth()

	pool := NewPool([]orchestrator.Worker{sandboxWorker}, PoolConfig{
		Size:     1,
		Strategy: LBRoundRobin,
		HarnessResolver: func(role string) harness.Harness {
			return liveSandboxCancelHarness{started: started}
		},
	})
	engine := orchestrator.NewDAGEngine()
	engine.SetRequireSandbox(true)
	engine.SetTokenPolicy(liveSandboxNoRecoveryPolicy{})
	hub := orchestrator.NewHub(singleNodeCoordinator{}, engine)
	hub.RegisterWorker(pool)

	store := receptionist.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("run cancelable live CubeSandbox DAG", workspace, receptionist.RouteDecision{
		TaskType: "general",
		Route:    "hub:auto",
	})
	runner := receptionist.NewWorkOrderRunner(store, hub, nil, receptionist.WithWorkOrderHeartbeatInterval(time.Millisecond))

	done := make(chan error, 1)
	go func() {
		done <- runner.Run(context.Background(), task.ID)
	}()

	var start liveSandboxCancelStart
	select {
	case start = <-started:
	case <-time.After(3 * time.Minute):
		logLiveSandboxStats(t, sandboxWorker)
		t.Fatal("live CubeSandbox cancel harness did not start")
	}
	if start.sandboxID == "" {
		t.Fatal("expected live CubeSandbox sandbox ID before cancellation")
	}
	t.Logf("live CubeSandbox cancel smoke acquired sandbox %s", start.sandboxID)

	if !runner.Cancel(task.ID, "cancel live CubeSandbox smoke") {
		t.Fatal("expected running live CubeSandbox work order to be cancelable")
	}

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) && !strings.Contains(err.Error(), context.Canceled.Error()) {
			t.Fatalf("expected context.Canceled from live CubeSandbox runner, got %v", err)
		}
	case <-time.After(90 * time.Second):
		logLiveSandboxStats(t, sandboxWorker)
		t.Fatal("live CubeSandbox runner did not finish after cancellation")
	}

	stored, _ := store.Get(task.ID)
	if stored.Status != "interrupted" || stored.Err != context.Canceled.Error() {
		t.Fatalf("expected interrupted task after live CubeSandbox cancel, got %#v", stored)
	}
	if err := waitForLiveSandboxRelease(true, sandboxWorker); err != nil {
		logLiveSandboxStats(t, sandboxWorker)
		t.Fatal(err)
	}
	logLiveSandboxStats(t, sandboxWorker)
}

type liveSandboxCancelStart struct {
	sandboxID string
}

type liveSandboxCancelHarness struct {
	started chan<- liveSandboxCancelStart
}

func (h liveSandboxCancelHarness) Name() string { return "live-sandbox-cancel" }

func (h liveSandboxCancelHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	if env.Workspace != "/workspace" {
		return harness.Output{}, fmt.Errorf("expected live sandbox workspace /workspace, got %q", env.Workspace)
	}
	if env.CommandRunner == nil {
		return harness.Output{}, fmt.Errorf("live sandbox command runner is required")
	}
	sandboxID := liveSandboxHandleID(env.CommandRunner)
	if sandboxID == "" {
		return harness.Output{}, fmt.Errorf("live CubeSandbox handle ID is required")
	}
	result, err := env.CommandRunner.Run(ctx, "printf 'live-cancel-started' > cancel-started.txt && pwd", env.Workspace)
	if err != nil {
		return harness.Output{}, err
	}
	if result.ExitCode != 0 {
		return harness.Output{}, fmt.Errorf("live CubeSandbox start marker failed: %s", result.Stderr)
	}
	if !strings.Contains(result.Stdout, "/workspace") {
		return harness.Output{}, fmt.Errorf("unexpected live CubeSandbox start marker output: %q", result.Stdout)
	}
	select {
	case h.started <- liveSandboxCancelStart{sandboxID: sandboxID}:
	default:
	}

	result, err = env.CommandRunner.Run(ctx, `python3 -c "import time; time.sleep(120)"`, env.Workspace)
	if err != nil {
		return harness.Output{}, err
	}
	if result.ExitCode != 0 {
		return harness.Output{}, fmt.Errorf("live CubeSandbox blocking command failed: %s", result.Stderr)
	}
	return harness.Output{}, fmt.Errorf("live CubeSandbox blocking command completed without cancellation")
}
