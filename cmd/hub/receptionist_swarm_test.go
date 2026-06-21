package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistSwarmShowsLocalControlPlaneOverview(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	shell := newSessionTestShell(t)
	shell.hub.RegisterCoordinator(coordinator.New(llm.NewClient(llm.Config{})))
	for i := 0; i < 11; i++ {
		seedAgentSession(t, shell, "coder", "branch", 100+i, "result")
	}
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := mm.CreateStore("coordinator-approved", "approved memory")
	if err != nil {
		t.Fatal(err)
	}
	shell.hub.SetMemoryManager(mm)
	attachMemoryStoreToCheckpoint(t, shell.hub.SessionStore(), store.ID, "researcher")
	seedSwarmTaskStatuses(t, shell)
	seedSwarmDAGNodeEvidence(t, shell)
	seedSwarmTokenPolicyEvidence(t, shell)
	shell.pool = worker.NewPool([]orchestrator.Worker{
		environmentTestWorker{name: "goroutine-a", backend: types.BackendGoroutine},
	}, worker.PoolConfig{Size: 1})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/swarm") {
			t.Fatal("expected /swarm to be handled")
		}
	})
	for _, want := range []string{
		"Agent Hub swarm overview",
		"scope=local_control_plane",
		"live_cubesandbox_two_worker_proven=false",
		"production_fleet=false",
		"agents=10 | max_roster=20 | roster_contract=ok",
		"agent_capabilities=prompted:10 | fixed_model:3 | tool_bindings=14 | unique_tools=5 | skill_bindings=14 | required_skills=0 | unique_skills=7 | mcp_bindings=6 | required_mcp=0 | unique_mcp=2 | formal_harnesses=10 | missing_harnesses=0 | capability_profiles=6",
		"tasks=7 | queued=1 | running=1 | waiting=1 | failed=1 | completed=3 | interrupted=0",
		"dag_plan_nodes=34 | edges=29 | root_nodes=7 | join_nodes=1 | parallel_ready=7 | sandbox_plans=7 | checkpoint_plans=7 | retry_policy_nodes=34 | retry_budget=68",
		"dag_nodes=4 | running=1 | completed=2 | failed=1 | sandbox_required=2 | sandbox_backend=3 | goroutine_backend=1 | degraded=1 | recovered=1 | models=3",
		"pipeline_templates=3 | dag_templates=2 | stage_pipelines=1",
		"sessions=11 | agents_with_sessions=1 | over_target_agents=1 | session_target_per_agent=10 | session_snapshots=11 | execution_checkpoints=1",
		"memory_stores=1 | memory_mounted_checkpoints=1 | memory_mounted_sessions=1",
		"token_policy_decisions=1 | model_overrides=1 | checkpoint_preferences=1 | semantic_review_retries=1 | replacement_suggestions=1 | user_feedback_evidence=1 | scope=local_partial",
		"launch_lifecycle_records=0 | launching=0 | launched=0 | failed=0 | admitted=0 | retiring=0 | retired=0 | retire_failed=0 | other=0 | model_bound=0 | session_bound=0 | checkpoint_bound=0 | formal_harnesses=0 | missing_harnesses=0 | skill_bound=0 | mcp_bound=0",
		"vault_refs=redacted",
		"workers=1 | pool_size=1",
		"detail_commands=/agents,/skills,/agent-sessions <agent>,/task-sessions <id>,/memory-stores,/environments,/vaults,/pipelines",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("swarm overview missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistSwarmShowsDAGPlanShapeSummary(t *testing.T) {
	shell := &receptionistShell{store: receptionistpolicy.NewWorkOrderStore("")}
	shell.store.Create("research agent swarm architectures", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "deep-research",
		Route:    "dag:three-way-research",
	})

	out := shell.renderSwarm()
	want := "dag_plan_nodes=4 | edges=3 | root_nodes=3 | join_nodes=1 | parallel_ready=3 | sandbox_plans=1 | checkpoint_plans=1 | retry_policy_nodes=4 | retry_budget=8"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing DAG plan shape summary %q:\n%s", want, out)
	}
	for _, forbidden := range []string{"Research related work branch", "Merge branches into a Markdown report"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("swarm DAG plan summary leaked plan goal detail %q:\n%s", forbidden, out)
		}
	}
}

func TestReceptionistSwarmShowsDAGNodeExecutionSummary(t *testing.T) {
	shell := &receptionistShell{store: receptionistpolicy.NewWorkOrderStore("")}
	seedSwarmDAGNodeEvidence(t, shell)

	out := shell.renderSwarm()
	want := "dag_nodes=3 | running=1 | completed=1 | failed=1 | sandbox_required=2 | sandbox_backend=2 | goroutine_backend=1 | degraded=1 | recovered=1 | models=2"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing DAG node execution summary %q:\n%s", want, out)
	}
	for _, forbidden := range []string{"workspace=", "artifact_dir=", "failure.log", "prompt"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("swarm DAG node summary leaked execution detail %q:\n%s", forbidden, out)
		}
	}
}

func TestReceptionistSwarmShowsTokenPolicySummary(t *testing.T) {
	shell := &receptionistShell{store: receptionistpolicy.NewWorkOrderStore("")}
	seedSwarmTokenPolicyEvidence(t, shell)

	out := shell.renderSwarm()
	want := "token_policy_decisions=1 | model_overrides=1 | checkpoint_preferences=1 | semantic_review_retries=1 | replacement_suggestions=1 | user_feedback_evidence=1 | scope=local_partial"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing token policy summary %q:\n%s", want, out)
	}
	if strings.Contains(out, "complete_token_efficiency_engine=true") {
		t.Fatalf("swarm output must not overstate token policy scope:\n%s", out)
	}
}

func TestReceptionistSwarmShowsLaunchLifecycleSummary(t *testing.T) {
	statusPath := filepath.Join(t.TempDir(), "launch-status.json")
	status := worker.NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time {
		return time.Unix(20, 0)
	})
	reqFailed := worker.WorkerLaunchRequest{
		ID:                "req-failed",
		Backend:           types.BackendSandbox,
		AgentRole:         "coder",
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
	}
	if err := status.RecordLaunchAttempt(context.Background(), reqFailed, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	if err := status.RecordLaunchFailure(context.Background(), reqFailed, "launch-sandbox", errors.New("secret-token-value unavailable")); err != nil {
		t.Fatal(err)
	}
	reqRetired := worker.WorkerLaunchRequest{ID: "req-retired", Backend: types.BackendSandbox}
	if err := status.RecordLaunchSuccess(context.Background(), reqRetired, "sandbox-retired"); err != nil {
		t.Fatal(err)
	}
	if err := status.MarkAdmitted(context.Background(), reqRetired.ID, "sandbox-retired", types.BackendSandbox); err != nil {
		t.Fatal(err)
	}
	if err := status.MarkRetired(context.Background(), reqRetired.ID, "sandbox-retired", types.BackendSandbox); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", statusPath)

	out := (&receptionistShell{}).renderSwarm()
	want := "launch_lifecycle_records=2 | launching=0 | launched=0 | failed=1 | admitted=0 | retiring=0 | retired=1 | retire_failed=0 | other=0 | model_bound=1 | session_bound=1 | checkpoint_bound=1 | formal_harnesses=1 | missing_harnesses=0 | skill_bound=1 | mcp_bound=1"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing launch lifecycle summary %q:\n%s", want, out)
	}
	for _, forbidden := range []string{"secret-command", "secret-token-value", "TOKEN"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("swarm launch summary leaked MCP secret-bearing detail %q:\n%s", forbidden, out)
		}
	}
}

func seedSwarmTaskStatuses(t *testing.T, shell *receptionistShell) {
	t.Helper()
	if shell.store == nil {
		shell.store = receptionistpolicy.NewWorkOrderStore("")
	}
	seedSwarmTaskStatus(t, shell, "queued task", "queued", "")
	seedSwarmTaskStatus(t, shell, "running task", "running", "")
	seedSwarmTaskStatus(t, shell, "waiting task", "waiting", "whole plan approval")
	seedSwarmTaskStatus(t, shell, "failed task", "failed", "")
	seedSwarmTaskStatus(t, shell, "completed task", "completed", "")
}

func seedSwarmTaskStatus(t *testing.T, shell *receptionistShell, goal, status, waitingOn string) {
	t.Helper()
	task := shell.store.Create(goal, "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = status
		task.WaitingOn = waitingOn
	})
}

func seedSwarmDAGNodeEvidence(t *testing.T, shell *receptionistShell) {
	t.Helper()
	if shell.store == nil {
		shell.store = receptionistpolicy.NewWorkOrderStore("")
	}
	task := shell.store.Create("DAG node task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "software-development", Route: "dag:software-watch"})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "completed"
		task.NodeRuns["code"] = orchestrator.NodeRunRecord{
			NodeID:         "code",
			Status:         "completed",
			Backend:        types.BackendSandbox,
			RequireSandbox: true,
			Model:          "code-model",
		}
		task.NodeRuns["review"] = orchestrator.NodeRunRecord{
			NodeID:    "review",
			Status:    "running",
			Backend:   types.BackendGoroutine,
			Model:     "review-model",
			Recovered: true,
		}
		task.NodeRuns["test"] = orchestrator.NodeRunRecord{
			NodeID:         "test",
			Status:         "failed",
			Backend:        types.BackendSandbox,
			RequireSandbox: true,
			Model:          "code-model",
			Degraded:       true,
			Error:          "failure.log captured",
		}
	})
}

func seedSwarmTokenPolicyEvidence(t *testing.T, shell *receptionistShell) {
	t.Helper()
	if shell.store == nil {
		shell.store = receptionistpolicy.NewWorkOrderStore("")
	}
	task := shell.store.Create("token policy task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "completed"
		task.NodeRuns["code"] = orchestrator.NodeRunRecord{
			NodeID:  "code",
			Status:  "completed",
			Backend: types.BackendSandbox,
			Model:   "lean-model",
			TokenPolicy: types.TokenPolicyDecision{
				Applied:               true,
				ModelOverride:         "lean-model",
				CheckpointPreference:  "reuse_successful_role_checkpoint",
				RetryPreference:       "semantic_review",
				ReplacementPreference: "consider_replacement",
				Reason:                "history selected lean-model for role coder",
				Evidence: []types.TokenPolicyEvidence{{
					Kind:     "user_feedback",
					Model:    "expensive-model",
					Feedback: "too expensive for this role",
				}},
			},
		}
	})
}

func TestReceptionistSwarmFlagsRosterContractViolation(t *testing.T) {
	shell := &receptionistShell{
		hub:  orchestrator.NewHub(staticRosterCoordinator{roster: makeAgentRoster(21)}, orchestrator.NewDAGEngine()),
		pool: worker.NewPool(nil, worker.PoolConfig{Size: 1}),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/swarm") {
			t.Fatal("expected /swarm to be handled")
		}
	})
	if !strings.Contains(out, "agents=21 | max_roster=20 | roster_contract=invalid") {
		t.Fatalf("swarm should flag invalid roster contract:\n%s", out)
	}
}

func TestReceptionistHelpShowsSwarmCommand(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/swarm") {
		t.Fatalf("help should advertise /swarm:\n%s", shell.renderHelp())
	}
}
