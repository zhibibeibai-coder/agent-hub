package worker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/tokenpolicy"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently(t *testing.T) {
	cfg := loadLiveCubeSandboxSmokeConfig(t, "AGENT_HUB_RUN_CUBESANDBOX_PARALLEL_SMOKE")
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}
	tracker := newLiveSandboxOverlapTracker(2)
	sandboxA := NewSandboxWorker("sandbox-a", llm.NewClient(llm.Config{}), cfg.sandboxConfig())
	sandboxB := NewSandboxWorker("sandbox-b", llm.NewClient(llm.Config{}), cfg.sandboxConfig())
	workers := []orchestrator.Worker{
		sandboxA,
		sandboxB,
	}
	pool := NewPool(workers, PoolConfig{
		Size:     2,
		Strategy: LBRoundRobin,
		HarnessResolver: func(role string) harness.Harness {
			return liveSandboxBarrierHarness{tracker: tracker}
		},
	})

	engine := orchestrator.NewDAGEngine()
	engine.SetRequireSandbox(true)
	engine.SetTokenPolicy(liveSandboxNoRecoveryPolicy{})
	hub := orchestrator.NewHub(nil, engine)
	hub.RegisterWorker(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	result, err := hub.RunDAGWithOptions(ctx, &types.DAG{
		Name: "live CubeSandbox parallel siblings",
		Nodes: []*types.Node{
			liveSandboxNode("research_a"),
			liveSandboxNode("research_b"),
		},
	}, orchestrator.RunOptions{
		HostWorkspaceRoot: workspace,
	})
	releaseErr := waitForLiveSandboxRelease(false, sandboxA, sandboxB)
	logLiveSandboxStats(t, sandboxA, sandboxB)
	if err != nil {
		if releaseErr != nil {
			t.Logf("live CubeSandbox release evidence incomplete after RunDAG error: %v", releaseErr)
		}
		t.Fatalf("RunDAG returned error: %v", err)
	}
	if len(result.Errors) != 0 {
		if releaseErr != nil {
			t.Logf("live CubeSandbox release evidence incomplete after DAG errors: %v", releaseErr)
		}
		t.Fatalf("expected clean live sandbox DAG run, got errors=%v", result.Errors)
	}
	if tracker.peakConcurrency() != 2 || !tracker.overlapped("research_a", "research_b") {
		t.Fatalf("expected live sandbox command windows to overlap, peak=%d", tracker.peakConcurrency())
	}
	if tracker.uniqueHandleCount() != 2 {
		t.Fatalf("expected two distinct live CubeSandbox handles, got %d", tracker.uniqueHandleCount())
	}
	if err := waitForLiveSandboxRelease(true, sandboxA, sandboxB); err != nil {
		logLiveSandboxStats(t, sandboxA, sandboxB)
		t.Fatal(err)
	}
	logLiveSandboxStats(t, sandboxA, sandboxB)
	for _, nodeID := range []string{"research_a", "research_b"} {
		run := result.NodeRuns[nodeID]
		if run.NodeID != nodeID || run.Backend != types.BackendSandbox || !run.RequireSandbox || !run.Success {
			t.Fatalf("expected successful required sandbox run record for %s, got %#v", nodeID, run)
		}
		if run.WorkerName == "" {
			t.Fatalf("expected worker ledger name for %s, got %#v", nodeID, run)
		}
		if result.NodeCheckpoints[nodeID] == "" {
			t.Fatalf("expected checkpoint for %s, got %#v", nodeID, result.NodeCheckpoints)
		}
		if output := result.NodeOutput[nodeID]; output == "" {
			t.Fatalf("expected live sandbox output for %s", nodeID)
		}
	}
}

func waitForLiveSandboxRelease(requireCreated bool, workers ...*SandboxWorker) error {
	deadline := time.Now().Add(30 * time.Second)
	for {
		allReleased := true
		for _, worker := range workers {
			stats := worker.FactoryStats()
			created := int64Stat(stats, "created")
			destroyed := int64Stat(stats, "destroyed")
			active := int64Stat(stats, "active")
			if active != 0 || (requireCreated && (created < 1 || destroyed < 1)) {
				allReleased = false
				break
			}
		}
		if allReleased {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("live CubeSandbox workers did not release/destroy acquired handles")
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func logLiveSandboxStats(t *testing.T, workers ...*SandboxWorker) {
	t.Helper()
	for _, worker := range workers {
		t.Logf("%s factory stats: %#v", worker.Name(), worker.FactoryStats())
	}
}

type liveSandboxNoRecoveryPolicy struct{}

func (liveSandboxNoRecoveryPolicy) Decide(tokenpolicy.Input) types.TokenPolicyDecision {
	return types.TokenPolicyDecision{
		Applied:         true,
		RetryPreference: "semantic_review",
		Reason:          "live CubeSandbox smoke should not fan out recovery sandbox creates",
	}
}

func int64Stat(stats map[string]any, key string) int64 {
	switch value := stats[key].(type) {
	case int64:
		return value
	case int:
		return int64(value)
	default:
		return 0
	}
}
