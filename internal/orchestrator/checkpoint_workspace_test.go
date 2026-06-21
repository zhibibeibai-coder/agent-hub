package orchestrator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type failingCheckpointWorker struct{}

func (failingCheckpointWorker) Name() string { return "failing-sandbox" }

func (failingCheckpointWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (failingCheckpointWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	artifactPath := filepath.Join(spec.ArtifactDir, "failure.log")
	_ = os.MkdirAll(spec.ArtifactDir, 0755)
	_ = os.WriteFile(artifactPath, []byte("sandbox unavailable"), 0644)
	return types.Result{
		TaskID:               spec.TaskID,
		Error:                "required sandbox unavailable",
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Artifacts:            map[string]string{"failure.log": artifactPath},
		Backend:              spec.Backend,
		Degraded:             true,
		FallbackReason:       "required sandbox unavailable",
	}, errors.New("required sandbox unavailable")
}

type degradedSuccessWorker struct{}

func (degradedSuccessWorker) Name() string { return "degraded-success" }

func (degradedSuccessWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (degradedSuccessWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	return types.Result{
		TaskID:               spec.TaskID,
		Output:               "host fallback output",
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              types.BackendSandbox,
		Degraded:             true,
		FallbackReason:       "sandbox factory unavailable",
	}, nil
}

type fakeWorkspaceSnapshotBackend struct {
	restoreCalls int
	captureCalls int
	capturedName string
	capturedRoot string
}

func (b *fakeWorkspaceSnapshotBackend) Restore(store *session.Store, snapshotRef, targetDir string) error {
	b.restoreCalls++
	if store.GetWorkspaceSnapshot(snapshotRef) == nil {
		return errors.New("missing fake snapshot")
	}
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(targetDir, "restored.txt"), []byte(snapshotRef), 0644)
}

func (b *fakeWorkspaceSnapshotBackend) Capture(store *session.Store, sourceDir string, opts session.WorkspaceSnapshotOptions) (string, error) {
	b.captureCalls++
	b.capturedName = opts.Name
	b.capturedRoot = opts.RootDir
	return store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: sourceDir,
		StoredPath: "fake://" + opts.Name,
		Backend:    "fake",
	}), nil
}

func (b *fakeWorkspaceSnapshotBackend) Description() string {
	return "fake"
}

func TestDAGEngineUsesWorkspaceSnapshotBackendForRestoreAndCapture(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	inputWorkspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: "fake-source",
		StoredPath: "fake://baseline",
		Backend:    "fake",
	})
	baselineSessionID := store.NewSession("baseline", "workspace backend seam")
	baselineCheckpointID, err := store.NewCheckpoint(baselineSessionID, &session.Checkpoint{
		SessionID:            baselineSessionID,
		WorkspaceSnapshotRef: inputWorkspaceRef,
		Goal:                 "workspace backend seam",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		Context:              map[string]any{"seed": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	backend := &fakeWorkspaceSnapshotBackend{}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.SetWorkspaceSnapshotBackend(backend)

	node := &types.Node{
		ID: "code",
		Task: types.Task{
			ID:    "code",
			Goal:  "use restored workspace",
			Input: "implement",
			Agent: types.AgentSpec{Role: "coder"},
		},
	}
	spec, sessionID, err := engine.buildExecutionSpec(node, &phase1RunContext{
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	}, &RunResult{})
	if err != nil {
		t.Fatalf("buildExecutionSpec returned error: %v", err)
	}
	if backend.restoreCalls != 1 {
		t.Fatalf("expected restore through workspace backend, got %d calls", backend.restoreCalls)
	}
	if data, err := os.ReadFile(filepath.Join(spec.WorkspaceDir, "restored.txt")); err != nil || string(data) != inputWorkspaceRef {
		t.Fatalf("expected fake backend restore output, data=%q err=%v", string(data), err)
	}

	res := &types.Result{
		TaskID:               "code",
		Output:               "done",
		Model:                "fake",
		Tokens:               1,
		Backend:              types.BackendGoroutine,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
	}
	engine.recordNodeExecution(node, sessionID, spec, res, time.Millisecond)

	if backend.captureCalls != 1 {
		t.Fatalf("expected capture through workspace backend, got %d calls", backend.captureCalls)
	}
	if backend.capturedRoot == "" || !strings.Contains(backend.capturedName, "code-") {
		t.Fatalf("expected capture options to include root and node name, root=%q name=%q", backend.capturedRoot, backend.capturedName)
	}
	checkpoint := store.GetCheckpoint(res.CheckpointID)
	if checkpoint == nil {
		t.Fatalf("checkpoint %s not found", res.CheckpointID)
	}
	outputSnapshot := store.GetWorkspaceSnapshot(checkpoint.WorkspaceSnapshotRef)
	if outputSnapshot == nil || outputSnapshot.Backend != "fake" {
		t.Fatalf("expected fake output workspace snapshot, got %#v", outputSnapshot)
	}
}

func TestRecordNodeExecutionCapturesNewWorkspaceSnapshotWhenWorkerReturnsInputRef(t *testing.T) {
	tmp := t.TempDir()
	baselineDir := filepath.Join(tmp, "baseline")
	if err := os.MkdirAll(baselineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baselineDir, "before.txt"), []byte("before"), 0644); err != nil {
		t.Fatal(err)
	}

	store := session.NewStore()
	inputWorkspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: baselineDir,
		StoredPath: baselineDir,
	})
	sessionID := store.NewSession("coder", "capture node output")

	workspaceDir := filepath.Join(tmp, "node-workspace")
	if err := os.MkdirAll(workspaceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspaceDir, "after.txt"), []byte("after"), 0644); err != nil {
		t.Fatal(err)
	}

	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	res := &types.Result{
		TaskID:               "code",
		Output:               "done",
		Model:                "fake",
		Tokens:               1,
		Backend:              types.BackendGoroutine,
		WorkspaceSnapshotRef: inputWorkspaceRef,
	}
	spec := types.ExecutionSpec{
		InputCheckpointID:    "ckpt-parent",
		WorkspaceSnapshotRef: inputWorkspaceRef,
		WorkspaceDir:         workspaceDir,
		MergedContext:        map[string]any{},
		Goal:                 "capture node output",
		Agent:                types.AgentSpec{Role: "coder"},
	}

	engine.recordNodeExecution(&types.Node{ID: "code"}, sessionID, spec, res, time.Millisecond)

	if res.CheckpointID == "" {
		t.Fatalf("expected checkpoint id to be assigned")
	}
	checkpoint := store.GetCheckpoint(res.CheckpointID)
	if checkpoint == nil {
		t.Fatalf("checkpoint %s not found", res.CheckpointID)
	}
	if checkpoint.WorkspaceSnapshotRef == "" || checkpoint.WorkspaceSnapshotRef == inputWorkspaceRef {
		t.Fatalf("expected a new output workspace snapshot, got %q input=%q", checkpoint.WorkspaceSnapshotRef, inputWorkspaceRef)
	}
	outputSnapshot := store.GetWorkspaceSnapshot(checkpoint.WorkspaceSnapshotRef)
	if outputSnapshot == nil {
		t.Fatalf("output workspace snapshot %s not found", checkpoint.WorkspaceSnapshotRef)
	}
	data, err := os.ReadFile(filepath.Join(outputSnapshot.StoredPath, "after.txt"))
	if err != nil {
		t.Fatalf("expected output file in captured snapshot: %v", err)
	}
	if string(data) != "after" {
		t.Fatalf("unexpected captured output content: %q", string(data))
	}
}

func TestExecuteDAGRejectsDegradedSuccessWhenSandboxRequired(t *testing.T) {
	tmp := t.TempDir()
	baselineDir := filepath.Join(tmp, "baseline")
	if err := os.MkdirAll(baselineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baselineDir, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}

	store := session.NewStore()
	baselineSessionID := store.NewSession("baseline", "reject degraded sandbox success")
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: baselineDir,
		StoredPath: baselineDir,
	})
	baselineCheckpointID, err := store.NewCheckpoint(baselineSessionID, &session.Checkpoint{
		SessionID:            baselineSessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "reject degraded sandbox success",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		Context:              map[string]any{"seed": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.SetRequireSandbox(true)
	engine.RegisterWorker(degradedSuccessWorker{})

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "reject degraded sandbox success",
		Nodes: []*types.Node{{
			ID: "sandbox_node",
			Task: types.Task{
				ID:    "sandbox_node",
				Goal:  "must run in real sandbox",
				Agent: types.AgentSpec{Role: "coder"},
			},
		}},
	}, &phase1RunContext{
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned unexpected top-level error: %v", err)
	}
	if len(result.Errors) == 0 {
		t.Fatalf("expected required sandbox result rejection")
	}
	checkpointID := result.NodeCheckpoints["sandbox_node"]
	if checkpointID == "" {
		t.Fatalf("expected rejected degraded result to produce failed checkpoint, got %#v", result.NodeCheckpoints)
	}
	checkpoint := store.GetCheckpoint(checkpointID)
	if checkpoint == nil {
		t.Fatalf("checkpoint %s not found", checkpointID)
	}
	if checkpoint.Success {
		t.Fatalf("degraded required-sandbox result must not be recorded as successful checkpoint")
	}
	if !checkpoint.Degraded || !strings.Contains(checkpoint.FallbackReason, "required sandbox result rejected") {
		t.Fatalf("expected required-sandbox rejection provenance, degraded=%v reason=%q", checkpoint.Degraded, checkpoint.FallbackReason)
	}
	if result.NodeOutput["sandbox_node"] != "host fallback output" {
		t.Fatalf("expected rejected output to remain available for diagnostics, got %#v", result.NodeOutput)
	}
}

func TestEnforceRequiredSandboxResultRejectsNonSandboxBackend(t *testing.T) {
	res := &types.Result{
		Backend: types.BackendGoroutine,
		Output:  "host result",
	}
	err := enforceRequiredSandboxResult(types.ExecutionSpec{RequireSandbox: true}, res)
	if err == nil {
		t.Fatalf("expected non-sandbox backend to be rejected")
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "backend \"goroutine\" is not sandbox") {
		t.Fatalf("expected degraded non-sandbox rejection provenance, got degraded=%v reason=%q", res.Degraded, res.FallbackReason)
	}
}

func TestExecuteDAGRecordsFailedWorkerResultAsCheckpoint(t *testing.T) {
	tmp := t.TempDir()
	baselineDir := filepath.Join(tmp, "baseline")
	if err := os.MkdirAll(baselineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baselineDir, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}

	store := session.NewStore()
	baselineSessionID := store.NewSession("baseline", "sandbox failure provenance")
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: baselineDir,
		StoredPath: baselineDir,
	})
	baselineCheckpointID, err := store.NewCheckpoint(baselineSessionID, &session.Checkpoint{
		SessionID:            baselineSessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "sandbox failure provenance",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		Context:              map[string]any{"seed": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.SetRequireSandbox(true)
	engine.RegisterWorker(failingCheckpointWorker{})

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "sandbox failure provenance",
		Nodes: []*types.Node{{
			ID: "sandbox_node",
			Task: types.Task{
				ID:    "sandbox_node",
				Goal:  "run in required sandbox",
				Agent: types.AgentSpec{Role: "coder"},
			},
		}},
	}, &phase1RunContext{
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned unexpected top-level error: %v", err)
	}
	if len(result.Errors) == 0 {
		t.Fatalf("expected DAG errors for required sandbox failure")
	}
	checkpointID := result.NodeCheckpoints["sandbox_node"]
	if checkpointID == "" {
		t.Fatalf("expected failed node checkpoint to be recorded, got %#v", result.NodeCheckpoints)
	}
	checkpoint := store.GetCheckpoint(checkpointID)
	if checkpoint == nil {
		t.Fatalf("checkpoint %s not found", checkpointID)
	}
	if checkpoint.Success {
		t.Fatalf("expected failed checkpoint, got success checkpoint %#v", checkpoint)
	}
	if !checkpoint.Degraded || !strings.Contains(checkpoint.FallbackReason, "required sandbox unavailable") {
		t.Fatalf("expected degraded sandbox provenance, got degraded=%v reason=%q", checkpoint.Degraded, checkpoint.FallbackReason)
	}
	if len(checkpoint.ParentCheckpointIDs) != 1 || checkpoint.ParentCheckpointIDs[0] != baselineCheckpointID {
		t.Fatalf("expected baseline parent checkpoint, got %#v", checkpoint.ParentCheckpointIDs)
	}
	if checkpoint.Artifacts["failure.log"] == "" {
		t.Fatalf("expected failure artifact ref on checkpoint, got %#v", checkpoint.Artifacts)
	}
	failureRef := checkpoint.ArtifactRefs["failure.log"]
	if failureRef.Backend != "file" || failureRef.Namespace != "sandbox_node" || failureRef.LocalPath != filepath.Clean(checkpoint.Artifacts["failure.log"]) || failureRef.SHA256 == "" {
		t.Fatalf("expected structured failure artifact ref on checkpoint, got %#v", failureRef)
	}
	nodeFailureRef := result.NodeArtifactRefs["sandbox_node"]["failure.log"]
	if nodeFailureRef.Backend != "file" || nodeFailureRef.Namespace != "sandbox_node" || nodeFailureRef.SHA256 == "" {
		t.Fatalf("expected structured failure artifact ref in run node refs, got %#v", result.NodeArtifactRefs)
	}
	mergedFailureRef := result.ArtifactRefs["sandbox_node/failure.log"]
	if mergedFailureRef.Backend != "file" || mergedFailureRef.Name != "sandbox_node/failure.log" || mergedFailureRef.SHA256 == "" {
		t.Fatalf("expected structured failure artifact ref in run refs, got %#v", result.ArtifactRefs)
	}
	if result.NodeSessions["sandbox_node"] == "" || result.NodeBackends["sandbox_node"] != types.BackendSandbox {
		t.Fatalf("expected failed node session/backend refs, sessions=%#v backends=%#v", result.NodeSessions, result.NodeBackends)
	}
	run := result.NodeRuns["sandbox_node"]
	if run.NodeID != "sandbox_node" ||
		run.WorkerName != "failing-sandbox" ||
		run.Status != "failed" ||
		run.Success ||
		!run.RequireSandbox ||
		run.Backend != types.BackendSandbox ||
		run.InputCheckpointID != baselineCheckpointID ||
		run.OutputCheckpointID != checkpointID ||
		!run.Degraded ||
		run.ArtifactCount == 0 ||
		run.Error == "" {
		t.Fatalf("expected failed node run ledger with launch/result provenance, got %#v", run)
	}
	if smartest := store.GetSmartestCheckpoint("coder"); smartest != nil && smartest.ID == checkpointID {
		t.Fatalf("failed checkpoint must not become smartest recovery checkpoint")
	}
}

func TestExecuteDAGBlocksDependentsAfterFailedCheckpoint(t *testing.T) {
	tmp := t.TempDir()
	baselineDir := filepath.Join(tmp, "baseline")
	if err := os.MkdirAll(baselineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baselineDir, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}

	store := session.NewStore()
	baselineSessionID := store.NewSession("baseline", "blocked dependent")
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: baselineDir,
		StoredPath: baselineDir,
	})
	baselineCheckpointID, err := store.NewCheckpoint(baselineSessionID, &session.Checkpoint{
		SessionID:            baselineSessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "blocked dependent",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		Context:              map[string]any{"seed": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.SetRequireSandbox(true)
	engine.RegisterWorker(failingCheckpointWorker{})

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "blocked dependent",
		Nodes: []*types.Node{
			{
				ID: "sandbox_node",
				Task: types.Task{
					ID:    "sandbox_node",
					Goal:  "run in required sandbox",
					Agent: types.AgentSpec{Role: "coder"},
				},
			},
			{
				ID:        "downstream",
				DependsOn: []string{"sandbox_node"},
				Task: types.Task{
					ID:    "downstream",
					Goal:  "consume sandbox result",
					Agent: types.AgentSpec{Role: "reviewer"},
				},
			},
		},
	}, &phase1RunContext{
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned unexpected top-level error: %v", err)
	}
	if result.NodeCheckpoints["sandbox_node"] == "" {
		t.Fatalf("expected failed upstream checkpoint, got %#v", result.NodeCheckpoints)
	}
	if result.NodeCheckpoints["downstream"] != "" {
		t.Fatalf("downstream node should not execute after failed dependency, got checkpoint %q", result.NodeCheckpoints["downstream"])
	}
	foundBlocked := false
	for _, msg := range result.Errors {
		if strings.Contains(msg, "node downstream: blocked by failed dependency sandbox_node") {
			foundBlocked = true
		}
	}
	if !foundBlocked {
		t.Fatalf("expected blocked dependent error, got %#v", result.Errors)
	}
}

func TestBuildExecutionSpecCarriesRoleSkillsAndMCPServers(t *testing.T) {
	tmp := t.TempDir()
	baselineDir := filepath.Join(tmp, "baseline")
	if err := os.MkdirAll(baselineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baselineDir, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}

	store := session.NewStore()
	baselineSessionID := store.NewSession("baseline", "role capability binding")
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: baselineDir,
		StoredPath: baselineDir,
	})
	baselineCheckpointID, err := store.NewCheckpoint(baselineSessionID, &session.Checkpoint{
		SessionID:            baselineSessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "role capability binding",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		Context:              map[string]any{"seed": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	runCtx := &phase1RunContext{
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	}
	node := &types.Node{
		ID: "research",
		Task: types.Task{
			ID:    "task-research",
			Goal:  "research with role capability refs",
			Input: "compare two approaches",
			Agent: types.AgentSpec{
				Role:  "researcher",
				Tools: []string{"web_search"},
				Skills: []types.SkillBinding{
					{Name: "learn", Enabled: true, Config: map[string]any{"mode": "focused"}},
				},
				MCPServers: []types.MCPServerBinding{
					{Name: "knowledge-base", Transport: "stdio", Command: "kb-mcp", Args: []string{"--readonly"}, Enabled: true},
				},
			},
		},
	}

	spec, sessionID, err := engine.buildExecutionSpec(node, runCtx, &RunResult{})
	if err != nil {
		t.Fatalf("buildExecutionSpec returned error: %v", err)
	}
	if sessionID == "" || spec.InputCheckpointID != baselineCheckpointID {
		t.Fatalf("expected explicit baseline checkpoint binding, session=%q checkpoint=%q", sessionID, spec.InputCheckpointID)
	}
	if len(spec.Skills) != 1 || spec.Skills[0].Name != "learn" || spec.Skills[0].Config["mode"] != "focused" {
		t.Fatalf("expected role skills on execution spec, got %#v", spec.Skills)
	}
	if len(spec.MCPServers) != 1 || spec.MCPServers[0].Command != "kb-mcp" || spec.MCPServers[0].Args[0] != "--readonly" {
		t.Fatalf("expected role MCP refs on execution spec, got %#v", spec.MCPServers)
	}

	node.Task.Agent.Skills[0].Config["mode"] = "mutated"
	node.Task.Agent.MCPServers[0].Args[0] = "--mutated"
	if spec.Skills[0].Config["mode"] != "focused" {
		t.Fatalf("expected skill binding to be copied, got %#v", spec.Skills[0].Config)
	}
	if spec.MCPServers[0].Args[0] != "--readonly" {
		t.Fatalf("expected MCP binding args to be copied, got %#v", spec.MCPServers[0].Args)
	}
}
