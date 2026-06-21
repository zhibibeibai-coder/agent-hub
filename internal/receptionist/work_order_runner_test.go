package receptionist

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkOrderRunnerCompletesAndPersistsSessionRefs(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("run a swarm task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})

	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		return &orchestrator.RunResult{
			RunID:      "run-1",
			Goal:       task.Goal,
			NodeOutput: map[string]string{"n1": "done"},
			Artifacts:  map[string]string{"report": filepath.Join("outputs", "report.md")},
			ArtifactRefs: map[string]types.ArtifactRef{"report": {
				Name:      "report",
				Namespace: "run",
				Backend:   "file",
				Ref:       "file:outputs/report.md",
				LocalPath: filepath.Join("outputs", "report.md"),
				SHA256:    "report-sha",
			}},
			FinalOutput:          "done",
			SessionID:            "session-1",
			BaselineCheckpointID: "ckpt-0",
			NodeRuns: map[string]orchestrator.NodeRunRecord{"n1": {
				RunID:                "run-1",
				NodeID:               "n1",
				TaskID:               "task-n1",
				AgentRole:            "coder",
				WorkerName:           "sandbox-worker-1",
				Status:               "completed",
				Backend:              types.BackendSandbox,
				RequireSandbox:       true,
				InputSessionID:       "session-1/n1",
				InputCheckpointID:    "ckpt-0",
				OutputSessionID:      "session-1/n1",
				OutputCheckpointID:   "ckpt-1",
				WorkspaceSnapshotRef: "ws-1",
				MemoryProposalPolicy: "proposal_only",
				Recovered:            true,
				RecoverySource:       "smartest",
				RecoveryCheckpointID: "ckpt-smart",
				Degraded:             true,
				FallbackReason:       "optional sandbox fallback",
				Success:              true,
				ArtifactCount:        1,
				MemoryProposalCount:  1,
				Duration:             150 * time.Millisecond,
			}},
			NodeCheckpoints: map[string]string{"n1": "ckpt-1"},
			NodeSessions:    map[string]string{"n1": "session-1/n1"},
			NodeBackends:    map[string]types.BackendType{"n1": types.BackendSandbox},
			NodeArtifacts:   map[string]map[string]string{"n1": {"result": filepath.Join("outputs", "result.txt")}},
			NodeArtifactRefs: map[string]map[string]types.ArtifactRef{"n1": {"result": {
				Name:      "result",
				Namespace: "n1",
				Backend:   "file",
				Ref:       "file:outputs/result.txt",
				LocalPath: filepath.Join("outputs", "result.txt"),
				SHA256:    "result-sha",
			}}},
			NodeMemoryProposals: map[string][]types.MemoryProposal{"n1": {{
				Kind:           "pattern",
				ContentSummary: "workers propose memory only",
				WhyReusable:    "guards the coordinator approval boundary",
			}}},
			MemoryReviews: []types.MemoryReviewResult{{
				ProposalID: "memprop-1",
				Approved:   true,
				Reason:     "approved by coordinator",
				MemoryID:   "mem-1",
				MemoryPath: "n1/memprop-1.md",
			}},
		}, nil
	}))

	if err := runner.Run(context.Background(), task.ID); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	stored, _ := store.Get(task.ID)
	if stored.Status != "completed" || stored.Err != "" {
		t.Fatalf("unexpected completed task state: %#v", stored)
	}
	if stored.SessionID != "session-1" || stored.BaselineCheckpointID != "ckpt-0" {
		t.Fatalf("session refs were not persisted: %#v", stored)
	}
	if stored.RunID != "run-1" || stored.Result.RunID != "run-1" {
		t.Fatalf("run id was not persisted: %#v", stored)
	}
	if stored.NodeCheckpoints["n1"] != "ckpt-1" || stored.NodeBackends["n1"] != types.BackendSandbox {
		t.Fatalf("node lineage refs were not persisted: %#v", stored)
	}
	nodeRun := stored.NodeRuns["n1"]
	if nodeRun.RunID != "run-1" ||
		nodeRun.WorkerName != "sandbox-worker-1" ||
		nodeRun.InputCheckpointID != "ckpt-0" ||
		nodeRun.OutputCheckpointID != "ckpt-1" ||
		!nodeRun.RequireSandbox ||
		!nodeRun.Recovered ||
		nodeRun.RecoveryCheckpointID != "ckpt-smart" ||
		!nodeRun.Degraded ||
		nodeRun.ArtifactCount != 1 ||
		nodeRun.MemoryProposalCount != 1 {
		t.Fatalf("node run ledger was not persisted: %#v", stored.NodeRuns)
	}
	if stored.Artifacts["report"] == "" || stored.Result == nil {
		t.Fatalf("artifacts/result were not persisted: %#v", stored)
	}
	if stored.ArtifactRefs["report"].SHA256 != "report-sha" || stored.Result.ArtifactRefs["report"].SHA256 != "report-sha" {
		t.Fatalf("structured top-level artifact refs were not persisted: task=%#v result=%#v", stored.ArtifactRefs, stored.Result.ArtifactRefs)
	}
	if stored.NodeArtifacts["n1"]["result"] == "" {
		t.Fatalf("node artifacts were not persisted: %#v", stored)
	}
	if stored.NodeArtifactRefs["n1"]["result"].SHA256 != "result-sha" {
		t.Fatalf("structured node artifact refs were not persisted: %#v", stored.NodeArtifactRefs)
	}
	stored.ArtifactRefs["report"] = types.ArtifactRef{SHA256: "mutated"}
	stored.NodeArtifactRefs["n1"]["result"] = types.ArtifactRef{SHA256: "mutated"}
	stored.NodeRuns["n1"] = orchestrator.NodeRunRecord{WorkerName: "mutated"}
	reloaded, _ := store.Get(task.ID)
	if reloaded.ArtifactRefs["report"].SHA256 != "report-sha" || reloaded.NodeArtifactRefs["n1"]["result"].SHA256 != "result-sha" {
		t.Fatalf("structured artifact ref clone isolation failed: %#v %#v", reloaded.ArtifactRefs, reloaded.NodeArtifactRefs)
	}
	if reloaded.NodeRuns["n1"].WorkerName != "sandbox-worker-1" {
		t.Fatalf("node run clone isolation failed: %#v", reloaded.NodeRuns)
	}
	if len(stored.NodeMemoryProposals["n1"]) != 1 {
		t.Fatalf("node memory proposals were not persisted: %#v", stored)
	}
	if len(stored.MemoryReviews) != 1 || !stored.MemoryReviews[0].Approved {
		t.Fatalf("memory reviews were not persisted: %#v", stored)
	}
}

func TestWorkOrderRunnerMarksFailuresForInspection(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("run a failing task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	expected := errors.New("sandbox unavailable")

	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		return nil, expected
	}))

	err := runner.Run(context.Background(), task.ID)
	if !errors.Is(err, expected) {
		t.Fatalf("expected failure to be returned, got %v", err)
	}
	stored, _ := store.Get(task.ID)
	if stored.Status != "failed" || stored.Err != expected.Error() {
		t.Fatalf("unexpected failed task state: %#v", stored)
	}
	if stored.Summary == "" || stored.FinishedAt.IsZero() {
		t.Fatalf("failure summary/timestamps were not recorded: %#v", stored)
	}
}

func TestWorkOrderRunnerPersistsTokenPolicyReplacementSuggestion(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("run a semantically risky task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})

	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		return &orchestrator.RunResult{
			RunID:      "run-policy-replacement",
			NodeOutput: map[string]string{"research": "needs semantic review"},
			NodeRuns: map[string]orchestrator.NodeRunRecord{"research": {
				NodeID: "research",
				Status: "failed",
				TokenPolicy: types.TokenPolicyDecision{
					ReplacementPreference: "consider_replacement",
					Reason:                "history for role researcher is failing or degraded; do not blindly retry",
				},
			}},
		}, nil
	}))

	if err := runner.Run(context.Background(), task.ID); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	stored, _ := store.Get(task.ID)
	if len(stored.NodeReplacements) != 1 || stored.NodeReplacements[0].Status != "suggested_by_policy" {
		t.Fatalf("expected token policy replacement suggestion, got %#v", stored.NodeReplacements)
	}
	if !strings.Contains(RenderWorkOrderSummary(stored), "suggested_by_policy") {
		t.Fatalf("summary should show token policy replacement suggestion")
	}
}

func TestWorkOrderRunnerUsesWorkOrderWorkspaceForHubExecution(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "seed.txt"), []byte("work-order-workspace"), 0644); err != nil {
		t.Fatal(err)
	}

	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("inspect saved workspace", workspace, RouteDecision{TaskType: "general", Route: "hub:auto"})
	worker := &workOrderWorkspaceWorker{}
	engine := orchestrator.NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(workOrderWorkspaceCoordinator{}, engine)
	runner := NewWorkOrderRunner(store, hub, nil)

	if err := runner.Run(context.Background(), task.ID); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if worker.seed != "work-order-workspace" {
		t.Fatalf("expected worker to execute against work order workspace, got %q", worker.seed)
	}
	stored, _ := store.Get(task.ID)
	if stored.Status != "completed" {
		t.Fatalf("unexpected task completion state: %#v", stored)
	}
	if stored.Result == nil || stored.Result.NodeOutput["inspect"] != "work-order-workspace" {
		t.Fatalf("expected result output from work order workspace, got %#v", stored.Result)
	}
}

type workOrderWorkspaceCoordinator struct{}

func (workOrderWorkspaceCoordinator) Decompose(ctx context.Context, goal string) (*types.DAG, error) {
	_ = ctx
	return &types.DAG{
		Name: goal,
		Nodes: []*types.Node{{
			ID: "inspect",
			Task: types.Task{
				ID:    "inspect",
				Goal:  goal,
				Agent: types.AgentSpec{Role: "tester"},
			},
		}},
	}, nil
}

func (workOrderWorkspaceCoordinator) Roster() []types.AgentSpec { return nil }

type workOrderWorkspaceWorker struct {
	seed string
}

func (w *workOrderWorkspaceWorker) Name() string { return "work-order-workspace-worker" }

func (w *workOrderWorkspaceWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

func (w *workOrderWorkspaceWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	data, err := os.ReadFile(filepath.Join(spec.WorkspaceDir, "seed.txt"))
	if err != nil {
		return types.Result{TaskID: spec.TaskID, Backend: spec.Backend}, err
	}
	w.seed = string(data)
	return types.Result{TaskID: spec.TaskID, Output: w.seed, Backend: spec.Backend}, nil
}
