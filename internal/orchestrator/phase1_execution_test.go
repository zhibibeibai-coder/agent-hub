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

func TestSanitizeFilesystemName_RemovesWindowsReservedChars(t *testing.T) {
	got := sanitizeFilesystemName(`goal: a/b\c*?"<>|`)
	if got != "goal--a-b-c------" {
		t.Fatalf("unexpected sanitized name: %q", got)
	}
}

func TestRunDAGWithOptionsUsesProvidedHostWorkspaceRoot(t *testing.T) {
	cwd := t.TempDir()
	hostWorkspace := t.TempDir()
	runWorkspace := filepath.Join(t.TempDir(), "run")
	if err := os.WriteFile(filepath.Join(cwd, "cwd-only.txt"), []byte("cwd"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostWorkspace, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hostWorkspace, ".gocache"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostWorkspace, ".gocache", "compiled.bin"), []byte("cache"), 0644); err != nil {
		t.Fatal(err)
	}

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(cwd); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	engine := NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	worker := &workspaceRootWorker{}
	engine.RegisterWorker(worker)
	hub := NewHub(nil, engine)
	dag := &types.DAG{
		Name: "workspace options",
		Nodes: []*types.Node{{
			ID: "inspect",
			Task: types.Task{
				ID:    "inspect",
				Goal:  "inspect workspace",
				Agent: types.AgentSpec{Role: "tester"},
			},
		}},
	}

	result, err := hub.RunDAGWithOptions(context.Background(), dag, RunOptions{
		HostWorkspaceRoot: hostWorkspace,
		RunWorkspaceRoot:  runWorkspace,
	})
	if err != nil {
		t.Fatalf("RunDAGWithOptions returned error: %v", err)
	}
	if len(result.Errors) != 0 {
		t.Fatalf("expected clean run, got %#v", result.Errors)
	}
	if result.NodeOutput["inspect"] != "seed" {
		t.Fatalf("expected worker to read explicit host workspace seed, got %#v", result.NodeOutput)
	}
	if len(worker.workspaceDirs) != 1 || !strings.HasPrefix(worker.workspaceDirs[0], filepath.Clean(runWorkspace)) {
		t.Fatalf("expected node workspace under provided run root, got %#v", worker.workspaceDirs)
	}
	if result.BaselineCheckpointID == "" {
		t.Fatal("expected baseline checkpoint")
	}
	baseline := hub.SessionStore().GetCheckpoint(result.BaselineCheckpointID)
	if baseline == nil {
		t.Fatalf("baseline checkpoint %s not found", result.BaselineCheckpointID)
	}
	snapshot := hub.SessionStore().GetWorkspaceSnapshot(baseline.WorkspaceSnapshotRef)
	if snapshot == nil {
		t.Fatalf("baseline workspace snapshot %s not found", baseline.WorkspaceSnapshotRef)
	}
	if !strings.HasPrefix(filepath.Clean(snapshot.StoredPath), filepath.Clean(runWorkspace)) {
		t.Fatalf("expected baseline snapshot under provided run root, got %q", snapshot.StoredPath)
	}
	if _, err := os.Stat(filepath.Join(snapshot.StoredPath, ".gocache", "compiled.bin")); !os.IsNotExist(err) {
		t.Fatalf("expected ignored cache to be absent from baseline snapshot, stat err=%v", err)
	}
}

type workspaceRootWorker struct {
	workspaceDirs []string
}

func (w *workspaceRootWorker) Name() string { return "workspace-root-worker" }

func (w *workspaceRootWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

func (w *workspaceRootWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.workspaceDirs = append(w.workspaceDirs, filepath.Clean(spec.WorkspaceDir))
	if _, err := os.Stat(filepath.Join(spec.WorkspaceDir, "cwd-only.txt")); !os.IsNotExist(err) {
		return types.Result{TaskID: spec.TaskID, Backend: spec.Backend}, fmt.Errorf("cwd-only file leaked into run workspace")
	}
	if _, err := os.Stat(filepath.Join(spec.WorkspaceDir, ".gocache", "compiled.bin")); !os.IsNotExist(err) {
		return types.Result{TaskID: spec.TaskID, Backend: spec.Backend}, fmt.Errorf("ignored cache leaked into run workspace")
	}
	data, err := os.ReadFile(filepath.Join(spec.WorkspaceDir, "seed.txt"))
	if err != nil {
		return types.Result{TaskID: spec.TaskID, Backend: spec.Backend}, err
	}
	return types.Result{TaskID: spec.TaskID, Output: string(data), Backend: spec.Backend}, nil
}
