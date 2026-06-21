package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/gitops"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type multiStageSoftwareHarness struct {
	mu                sync.Mutex
	started           map[string]time.Time
	finished          map[string]time.Time
	workspaces        map[string]string
	inputs            map[string]string
	expectedCodeNodes int
	codeStarted       int
	codeRelease       chan struct{}
	codeReleased      bool
}

func newMultiStageSoftwareHarness(expectedCodeNodes int) *multiStageSoftwareHarness {
	return &multiStageSoftwareHarness{
		started:           make(map[string]time.Time),
		finished:          make(map[string]time.Time),
		workspaces:        make(map[string]string),
		inputs:            make(map[string]string),
		expectedCodeNodes: expectedCodeNodes,
		codeRelease:       make(chan struct{}),
	}
}

func (h *multiStageSoftwareHarness) Name() string { return "multi-stage-software" }

func (h *multiStageSoftwareHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	nodeID := input.Task.ID
	h.mu.Lock()
	h.started[nodeID] = time.Now()
	h.workspaces[nodeID] = env.Workspace
	h.inputs[nodeID] = input.Task.Input + "\n" + input.Task.Goal
	h.mu.Unlock()

	if strings.HasPrefix(nodeID, "code_") {
		release := h.recordCodeStart()
		select {
		case <-release:
		case <-ctx.Done():
			return harness.Output{}, ctx.Err()
		}
		time.Sleep(100 * time.Millisecond)
		name := strings.TrimPrefix(nodeID, "code_")
		if err := os.WriteFile(filepath.Join(env.Workspace, "feature_"+name+".txt"), []byte(nodeID+"\n"), 0644); err != nil {
			return harness.Output{}, err
		}
	}

	h.mu.Lock()
	h.finished[nodeID] = time.Now()
	h.mu.Unlock()
	return harness.Output{Content: "completed " + nodeID, Model: "fake-software", TokensUsed: 5}, nil
}

func (h *multiStageSoftwareHarness) recordCodeStart() <-chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.codeStarted++
	if h.expectedCodeNodes <= 1 && !h.codeReleased {
		close(h.codeRelease)
		h.codeReleased = true
	}
	if h.expectedCodeNodes > 1 && h.codeStarted >= h.expectedCodeNodes && !h.codeReleased {
		close(h.codeRelease)
		h.codeReleased = true
	}
	return h.codeRelease
}

func TestReceptionistApproveSoftwareWorkOrderRunsParallelCodingThenIntegration(t *testing.T) {
	runner := gitops.ExecRunner{}
	repo := initReceptionistSoftwareRepo(t, runner)
	writeReceptionistMultiStageSoftwareDAG(t, repo)
	gitReceptionistOK(t, runner, repo, "add", "-A")
	gitReceptionistOK(t, runner, repo, "commit", "-m", "multi-stage software dag fixture")

	restoreCwd := chdirForReceptionistTest(t, repo)
	defer restoreCwd()

	h := newMultiStageSoftwareHarness(2)
	pool := worker.NewPool([]orchestrator.Worker{
		worker.NewGoroutineWorker("goroutine-software", llm.NewClient(llm.Config{})),
	}, worker.PoolConfig{
		Size:     2,
		Strategy: worker.LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return h
		},
	})
	engine := orchestrator.NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(pool)
	hub := orchestrator.NewHub(nil, engine)
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "work-orders.json"))
	task := store.Create("ship two parallel code changes and integrate them", repo, receptionistpolicy.RouteDecision{
		TaskType: "software-development",
		Route:    "dag:software-watch",
	})
	store.Update(task.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.WaitingOn = "whole plan approval"
	})
	shell := &receptionistShell{store: store, runner: receptionistpolicy.NewWorkOrderRunner(store, hub, nil)}

	captureStdout(t, func() {
		if !shell.handleBuiltIn("/approve 1") {
			t.Fatal("expected /approve to be handled")
		}
	})

	stored := waitForReceptionistTaskStatus(t, store, task.ID, "completed")
	assertParallelCodingEvidence(t, h, repo)
	for _, name := range []string{"a", "b"} {
		if got := readReceptionistFile(t, filepath.Join(repo, "feature_"+name+".txt")); got != "code_"+name+"\n" {
			t.Fatalf("source repo should receive feature %s from isolated worktree, got %q", name, got)
		}
		run := stored.NodeRuns["code_"+name]
		if !run.Success || run.Worktree.Status != "merged" || !run.Worktree.Merged {
			t.Fatalf("code_%s should record merged worktree evidence, got %#v", name, run)
		}
	}
	if stored.NodeRuns["review_a"].InputCheckpointID != stored.NodeCheckpoints["code_a"] ||
		stored.NodeRuns["review_b"].InputCheckpointID != stored.NodeCheckpoints["code_b"] {
		t.Fatalf("review nodes should consume their code checkpoints, runs=%#v checkpoints=%#v", stored.NodeRuns, stored.NodeCheckpoints)
	}
	integrateInput := stored.NodeRuns["integrate"].InputCheckpointID
	if !containsCheckpoint(integrateInput, stored.NodeCheckpoints["review_a"]) ||
		!containsCheckpoint(integrateInput, stored.NodeCheckpoints["review_b"]) {
		t.Fatalf("integrate should depend on both review checkpoints, input=%q checkpoints=%#v", integrateInput, stored.NodeCheckpoints)
	}
	if strings.TrimSpace(stored.Result.FinalOutput) != "completed integrate" {
		t.Fatalf("expected final integration output, got %q", stored.Result.FinalOutput)
	}
	if status := runner.Git(context.Background(), repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should stay clean after parallel branch merges, got %q", status.Stdout)
	}
}

func assertParallelCodingEvidence(t *testing.T, h *multiStageSoftwareHarness, repo string) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.workspaces["code_a"] == "" || h.workspaces["code_b"] == "" ||
		h.workspaces["code_a"] == repo || h.workspaces["code_b"] == repo ||
		h.workspaces["code_a"] == h.workspaces["code_b"] {
		t.Fatalf("coding nodes should run in distinct isolated worktrees, got %#v", h.workspaces)
	}
	if h.started["code_a"].IsZero() || h.started["code_b"].IsZero() {
		t.Fatalf("coding starts were not recorded: %#v", h.started)
	}
	if !(h.started["code_a"].Before(h.finished["code_b"]) && h.started["code_b"].Before(h.finished["code_a"])) {
		t.Fatalf("coding nodes should overlap, started=%#v finished=%#v", h.started, h.finished)
	}
}

func writeReceptionistMultiStageSoftwareDAG(t *testing.T, repo string) {
	t.Helper()
	pipelineDir := filepath.Join(repo, "pipelines")
	if err := os.MkdirAll(pipelineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pipelineDir, "software-watch-feature.yaml"), []byte(multiStageSoftwareDAGYAML()), 0644); err != nil {
		t.Fatal(err)
	}
}

func multiStageSoftwareDAGYAML() string {
	var b strings.Builder
	b.WriteString("name: \"software-watch-feature\"\nnodes:\n")
	for _, name := range []string{"a", "b"} {
		fmt.Fprintf(&b, `  - id: code_%s
    worktree:
      enabled: true
      base_ref: main
      branch: agent-hub/test/code-%s
      verification_commands:
        - git status --short
      auto_merge: true
      cleanup: true
    task:
      id: code_%s
      goal: "code feature %s"
      input: ""
      agent:
        name: "Coder%s"
        role: "coder"
        system_prompt: "Write a small feature file."
        tools: ["write_file"]
        max_retries: 1
`, name, name, name, name, strings.ToUpper(name))
	}
	for _, name := range []string{"a", "b"} {
		fmt.Fprintf(&b, `  - id: review_%s
    depends_on: [code_%s]
    task:
      id: review_%s
      goal: "review feature %s"
      input: ""
      agent:
        name: "Reviewer%s"
        role: "reviewer"
        system_prompt: "Review the upstream feature."
        tools: ["read_file"]
        max_retries: 1
`, name, name, name, name, strings.ToUpper(name))
	}
	b.WriteString(`  - id: integrate
    depends_on: [review_a, review_b]
    task:
      id: integrate
      goal: "integrate reviewed features"
      input: ""
      agent:
        name: "Integrator"
        role: "synthesizer"
        system_prompt: "Integrate reviewed branches."
        tools: ["read_file"]
        max_retries: 1
edges: []
`)
	return b.String()
}

func containsCheckpoint(joined, checkpointID string) bool {
	for _, part := range strings.Split(joined, ",") {
		if strings.TrimSpace(part) == checkpointID && checkpointID != "" {
			return true
		}
	}
	return false
}
