package orchestrator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type dagStateWorker struct {
	failNode map[string]bool
	outputs  map[string]string
}

func (w *dagStateWorker) Name() string { return "dag-state-worker" }

func (w *dagStateWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

func (w *dagStateWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	if w.failNode[spec.NodeID] {
		err := fmt.Errorf("intentional failure for %s", spec.NodeID)
		return types.Result{
			TaskID:  spec.TaskID,
			Error:   err.Error(),
			Backend: spec.Backend,
		}, err
	}
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  w.outputs[spec.NodeID],
		Backend: spec.Backend,
	}, nil
}

func TestExecuteDAGCompletesSuccessfulEmptyOutputNode(t *testing.T) {
	hub := newDAGStateTestHub(&dagStateWorker{outputs: map[string]string{"empty": ""}})
	result, err := hub.RunDAGWithOptions(context.Background(), &types.DAG{
		Name: "empty output success",
		Nodes: []*types.Node{{
			ID: "empty",
			Task: types.Task{
				ID:    "empty",
				Goal:  "succeed without output",
				Agent: types.AgentSpec{Role: "tester"},
			},
		}},
	}, RunOptions{HostWorkspaceRoot: seedWorkspace(t)})
	if err != nil {
		t.Fatalf("RunDAGWithOptions returned error: %v", err)
	}
	if len(result.Errors) != 0 {
		t.Fatalf("expected empty-output success to finish cleanly, got %#v", result.Errors)
	}
	if _, ok := result.NodeOutput["empty"]; !ok {
		t.Fatalf("expected empty-output node to be recorded as completed, got %#v", result.NodeOutput)
	}
	if result.NodeCheckpoints["empty"] == "" {
		t.Fatalf("expected checkpoint for empty-output node, got %#v", result.NodeCheckpoints)
	}
	if run := result.NodeRuns["empty"]; run.Status != "completed" || !run.Success {
		t.Fatalf("expected completed node run for empty-output node, got %#v", run)
	}
}

func TestExecuteDAGRejectsUnknownDependency(t *testing.T) {
	engine := NewDAGEngine()
	_, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "unknown dependency",
		Nodes: []*types.Node{{
			ID:        "child",
			DependsOn: []string{"missing"},
			Task:      types.Task{ID: "child"},
		}},
	}, &phase1RunContext{})
	if err == nil || !strings.Contains(err.Error(), "unknown node missing") {
		t.Fatalf("expected unknown dependency validation error, got %v", err)
	}
}

func TestExecuteDAGRejectsCycle(t *testing.T) {
	engine := NewDAGEngine()
	_, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "cycle",
		Nodes: []*types.Node{
			{ID: "a", DependsOn: []string{"b"}, Task: types.Task{ID: "a"}},
			{ID: "b", DependsOn: []string{"a"}, Task: types.Task{ID: "b"}},
		},
	}, &phase1RunContext{})
	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("expected cycle validation error, got %v", err)
	}
}

func TestExecuteDAGDoesNotUseSubstringErrorMatchForBlockedDependents(t *testing.T) {
	hub := newDAGStateTestHub(&dagStateWorker{failNode: map[string]bool{"aa": true}})
	result, err := hub.RunDAGWithOptions(context.Background(), &types.DAG{
		Name: "substring node ids",
		Nodes: []*types.Node{
			{
				ID: "aa",
				Task: types.Task{
					ID:    "aa",
					Goal:  "fail",
					Agent: types.AgentSpec{Role: "tester"},
				},
			},
			{
				ID:        "a",
				DependsOn: []string{"aa"},
				Task: types.Task{
					ID:    "a",
					Goal:  "should be explicitly blocked",
					Agent: types.AgentSpec{Role: "tester"},
				},
			},
		},
	}, RunOptions{HostWorkspaceRoot: seedWorkspace(t)})
	if err != nil {
		t.Fatalf("RunDAGWithOptions returned error: %v", err)
	}
	if result.NodeCheckpoints["a"] != "" {
		t.Fatalf("dependent node should not execute after failed dependency, got checkpoint %q", result.NodeCheckpoints["a"])
	}
	foundBlocked := false
	for _, msg := range result.Errors {
		if strings.Contains(msg, "node a: blocked by failed dependency aa") {
			foundBlocked = true
		}
	}
	if !foundBlocked {
		t.Fatalf("expected explicit blocked error for node a, got %#v", result.Errors)
	}
}

func newDAGStateTestHub(worker Worker) *Hub {
	engine := NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(worker)
	return NewHub(nil, engine)
}

func seedWorkspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}
	return dir
}
