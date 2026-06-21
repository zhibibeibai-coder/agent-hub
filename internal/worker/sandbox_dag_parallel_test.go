package worker

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestHubRunDAGExecutesReadySiblingNodesThroughSandboxWorkersConcurrently(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}
	runtime := newParallelSandboxRuntime(2)
	pool := NewPool([]orchestrator.Worker{
		sandboxWorkerWithRuntime("sandbox-a", runtime),
		sandboxWorkerWithRuntime("sandbox-b", runtime),
	}, PoolConfig{
		Size:     2,
		Strategy: LBRoundRobin,
		HarnessResolver: func(role string) harness.Harness {
			return parallelHarness{runtime: runtime}
		},
	})

	engine := orchestrator.NewDAGEngine()
	engine.SetRequireSandbox(true)
	hub := orchestrator.NewHub(nil, engine)
	hub.RegisterWorker(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result, err := hub.RunDAGWithOptions(ctx, &types.DAG{
		Name: "parallel sandbox siblings",
		Nodes: []*types.Node{
			parallelSandboxNode("research_a"),
			parallelSandboxNode("research_b"),
		},
	}, orchestrator.RunOptions{
		HostWorkspaceRoot: workspace,
	})
	if err != nil {
		t.Fatalf("RunDAG returned error: %v", err)
	}
	if len(result.Errors) != 0 {
		t.Fatalf("expected clean sandbox DAG run, got errors=%v", result.Errors)
	}
	if runtime.peakHarnessConcurrency() != 2 {
		t.Fatalf("expected sibling DAG nodes to overlap in sandbox harness, peak=%d events=%v", runtime.peakHarnessConcurrency(), runtime.events())
	}
	if runtime.uniqueAcquiredHandles() != 2 || runtime.releaseCount() != 2 || runtime.activeHandles() != 0 {
		t.Fatalf("expected two independent sandbox handles with release, events=%v", runtime.events())
	}
	if !runtime.sawWorkers("sandbox-a", "sandbox-b") {
		t.Fatalf("expected both sandbox workers to participate in DAG run, events=%v", runtime.events())
	}
	for _, nodeID := range []string{"research_a", "research_b"} {
		run := result.NodeRuns[nodeID]
		if run.NodeID != nodeID || run.Backend != types.BackendSandbox || !run.RequireSandbox || !run.Success {
			t.Fatalf("expected successful required sandbox run record for %s, got %#v", nodeID, run)
		}
		if result.NodeCheckpoints[nodeID] == "" {
			t.Fatalf("expected checkpoint for %s, got %#v", nodeID, result.NodeCheckpoints)
		}
	}
}

func parallelSandboxNode(id string) *types.Node {
	return &types.Node{
		ID: id,
		Task: types.Task{
			ID:    id,
			Goal:  "run " + id + " in isolated sandbox",
			Agent: types.AgentSpec{Role: "researcher"},
		},
	}
}

func chdirForTest(t *testing.T, dir string) func() {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Chdir(cwd); err != nil {
			t.Fatalf("restore cwd: %v", err)
		}
	}
}
