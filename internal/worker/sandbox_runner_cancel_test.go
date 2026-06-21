package worker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionist "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkOrderRunnerCancelPropagatesToLiveDAGSandboxRelease(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}
	restoreCwd := chdirForTest(t, workspace)
	defer restoreCwd()

	runtime := newParallelSandboxRuntime(1)
	started := make(chan struct{})
	startedOnce := &sync.Once{}
	pool := NewPool([]orchestrator.Worker{
		sandboxWorkerWithRuntime("sandbox-a", runtime),
	}, PoolConfig{
		Size:     1,
		Strategy: LBRoundRobin,
		HarnessResolver: func(role string) harness.Harness {
			return cancelAwareSandboxHarness{started: started, once: startedOnce}
		},
	})
	engine := orchestrator.NewDAGEngine()
	engine.SetRequireSandbox(true)
	hub := orchestrator.NewHub(singleNodeCoordinator{}, engine)
	hub.RegisterWorker(pool)

	store := receptionist.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("run cancelable sandbox DAG", workspace, receptionist.RouteDecision{
		TaskType: "general",
		Route:    "hub:auto",
	})
	runner := receptionist.NewWorkOrderRunner(store, hub, nil, receptionist.WithWorkOrderHeartbeatInterval(time.Millisecond))

	done := make(chan error, 1)
	go func() {
		done <- runner.Run(context.Background(), task.ID)
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("sandbox DAG node did not start")
	}
	if !runner.Cancel(task.ID, "cancel live sandbox DAG") {
		t.Fatal("expected running work order to be cancelable")
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled from runner, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("runner did not finish after cancellation")
	}

	stored, _ := store.Get(task.ID)
	if stored.Status != "interrupted" || stored.Err != context.Canceled.Error() {
		t.Fatalf("expected interrupted task after live sandbox cancel, got %#v", stored)
	}
	if runtime.releaseCount() != 1 || runtime.activeHandles() != 0 {
		t.Fatalf("cancel should release live DAG sandbox handle, releases=%d active=%d events=%v", runtime.releaseCount(), runtime.activeHandles(), runtime.events())
	}
}

type singleNodeCoordinator struct{}

func (singleNodeCoordinator) Roster() []types.AgentSpec { return nil }

func (singleNodeCoordinator) Decompose(ctx context.Context, goal string) (*types.DAG, error) {
	return &types.DAG{
		Name: goal,
		Nodes: []*types.Node{{
			ID: "sandbox_cancel",
			Task: types.Task{
				ID:    "sandbox_cancel",
				Goal:  goal,
				Agent: types.AgentSpec{Role: "coder"},
			},
		}},
	}, nil
}
