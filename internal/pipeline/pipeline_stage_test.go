package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type failingDecomposeCoordinator struct{}

func (f failingDecomposeCoordinator) Decompose(ctx context.Context, goal string) (*types.DAG, error) {
	return nil, errDecomposeCalled{}
}

func (f failingDecomposeCoordinator) Roster() []types.AgentSpec { return nil }

type errDecomposeCalled struct{}

func (errDecomposeCalled) Error() string {
	return "decompose should not be called for explicit pipeline stages"
}

type roleEchoWorker struct{}

func (w roleEchoWorker) Name() string { return "role-echo" }

func (w roleEchoWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

func (w roleEchoWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	return types.Result{
		TaskID:       spec.TaskID,
		Output:       "role=" + spec.Agent.Role,
		Model:        "role-echo",
		SessionID:    spec.InputSessionID,
		CheckpointID: spec.InputCheckpointID,
		Backend:      spec.Backend,
	}, nil
}

func TestPipelineStageAgentRoleRunsAsExplicitSingleNodeDAG(t *testing.T) {
	engine := orchestrator.NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(roleEchoWorker{})
	hub := orchestrator.NewHub(failingDecomposeCoordinator{}, engine)
	coord := coordinator.New(llm.NewClient(llm.Config{}))

	result, err := NewEngine(hub, llm.NewClient(llm.Config{}), coord).Run(context.Background(), &Pipeline{
		Name: "role-bound-pipeline",
		Stages: []Stage{{
			Name:        "write",
			Description: "write a result",
			AgentRole:   "writer",
			MaxRetries:  1,
			Gate:        &GateSpec{Type: "none"},
		}},
	}, "draft the final paper")
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if len(result.Errors) > 0 {
		t.Fatalf("expected no pipeline errors, got %#v", result.Errors)
	}
	if !strings.Contains(result.StageOutput["write"], "role=writer") {
		t.Fatalf("expected stage output from writer role, got %#v", result.StageOutput)
	}
	if got := result.NodeOutput["write/write"]; got != "role=writer" {
		t.Fatalf("expected stage node output to be namespaced as write/write with writer role, got %q from %#v", got, result.NodeOutput)
	}
	if result.NodeRuns["write/write"].MaxRetries != 1 {
		t.Fatalf("expected stage retry contract in node run ledger, got %#v", result.NodeRuns["write/write"])
	}
}

func TestBuildStageDAGUsesRosterAgentAndPromptOverride(t *testing.T) {
	coord := coordinator.New(llm.NewClient(llm.Config{}))
	engine := NewEngine(nil, nil, coord)

	dag, err := engine.buildStageDAG(Stage{
		Name:         "Paper Write",
		Description:  "write the paper",
		AgentRole:    "writer",
		SystemPrompt: "custom writing prompt",
		MaxRetries:   4,
	}, "stage input")
	if err != nil {
		t.Fatalf("buildStageDAG returned error: %v", err)
	}
	if len(dag.Nodes) != 1 {
		t.Fatalf("expected one stage node, got %#v", dag.Nodes)
	}
	node := dag.Nodes[0]
	if node.ID != "paper_write" || node.Task.ID != "paper_write" {
		t.Fatalf("expected safe stage node id paper_write, got node=%q task=%q", node.ID, node.Task.ID)
	}
	if node.Task.Agent.Role != "writer" || node.Task.Agent.Name != "PaperWriter" {
		t.Fatalf("expected roster writer agent, got %#v", node.Task.Agent)
	}
	if node.Task.Agent.SystemPrompt != "custom writing prompt" || node.Task.Agent.MaxRetries != 4 {
		t.Fatalf("expected stage overrides to be applied, got %#v", node.Task.Agent)
	}
	if node.Task.Input != "stage input" {
		t.Fatalf("expected stage input, got %q", node.Task.Input)
	}
}
