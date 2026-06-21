package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func TestReceptionistApproveSoftwareWorkOrderRunsFullSixteenNodeFlow(t *testing.T) {
	runner := gitops.ExecRunner{}
	repo := initReceptionistSoftwareRepo(t, runner)
	writeReceptionistFullSoftwareDAG(t, repo)
	gitReceptionistOK(t, runner, repo, "add", "-A")
	gitReceptionistOK(t, runner, repo, "commit", "-m", "full software dag fixture")

	restoreCwd := chdirForReceptionistTest(t, repo)
	defer restoreCwd()

	h := newMultiStageSoftwareHarness(3)
	pool := worker.NewPool([]orchestrator.Worker{
		worker.NewGoroutineWorker("goroutine-software", llm.NewClient(llm.Config{})),
	}, worker.PoolConfig{
		Size:     3,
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
	task := store.Create("ship a complete software feature through the swarm", repo, receptionistpolicy.RouteDecision{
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

	stored := waitForFullSoftwareTaskStatus(t, store, task.ID, "completed")
	assertFullSoftwareNodesCompleted(t, stored)
	assertFullSoftwareCodingParallel(t, h, repo)
	assertFullSoftwareCheckpointFlow(t, stored)
	for _, name := range []string{"watcher", "runner", "cli"} {
		if got := readReceptionistFile(t, filepath.Join(repo, "feature_"+name+".txt")); got != "code_"+name+"\n" {
			t.Fatalf("source repo should receive feature %s from isolated worktree, got %q", name, got)
		}
	}
	if strings.TrimSpace(stored.Result.FinalOutput) != "completed summarize" {
		t.Fatalf("expected final summary output, got %q", stored.Result.FinalOutput)
	}
	if !strings.Contains(shell.renderTaskSummary(task.ID), "node_progress:") ||
		!strings.Contains(shell.renderTaskSummary(task.ID), "worktrees:") {
		t.Fatalf("summary should expose full software task evidence")
	}
	if status := runner.Git(context.Background(), repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should stay clean after full software flow, got %q", status.Stdout)
	}
}

func assertFullSoftwareNodesCompleted(t *testing.T, task *workOrder) {
	t.Helper()
	nodes := fullSoftwareNodeIDs()
	if len(task.NodeRuns) != len(nodes) {
		t.Fatalf("expected %d node runs, got %d: %#v", len(nodes), len(task.NodeRuns), task.NodeRuns)
	}
	for _, nodeID := range nodes {
		run := task.NodeRuns[nodeID]
		if !run.Success || task.NodeCheckpoints[nodeID] == "" {
			t.Fatalf("node %s should complete with checkpoint, run=%#v checkpoint=%q", nodeID, run, task.NodeCheckpoints[nodeID])
		}
	}
}

func assertFullSoftwareCodingParallel(t *testing.T, h *multiStageSoftwareHarness, repo string) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	codeNodes := []string{"code_watcher", "code_runner", "code_cli"}
	workspaces := map[string]bool{}
	latestStart := time.Time{}
	earliestFinish := time.Time{}
	for _, nodeID := range codeNodes {
		workspace := h.workspaces[nodeID]
		if workspace == "" || workspace == repo || workspaces[workspace] {
			t.Fatalf("coding nodes should use distinct isolated worktrees, got %#v", h.workspaces)
		}
		workspaces[workspace] = true
		if latestStart.IsZero() || h.started[nodeID].After(latestStart) {
			latestStart = h.started[nodeID]
		}
		if earliestFinish.IsZero() || h.finished[nodeID].Before(earliestFinish) {
			earliestFinish = h.finished[nodeID]
		}
	}
	if latestStart.IsZero() || earliestFinish.IsZero() || !latestStart.Before(earliestFinish) {
		t.Fatalf("three coding nodes should overlap, started=%#v finished=%#v", h.started, h.finished)
	}
}

func assertFullSoftwareCheckpointFlow(t *testing.T, task *workOrder) {
	t.Helper()
	for _, name := range []string{"watcher", "runner", "cli"} {
		code := "code_" + name
		review := "review_" + name
		testNode := "test_" + name
		if task.NodeRuns[review].InputCheckpointID != task.NodeCheckpoints[code] {
			t.Fatalf("%s should consume %s checkpoint, run=%#v checkpoints=%#v", review, code, task.NodeRuns[review], task.NodeCheckpoints)
		}
		if task.NodeRuns[testNode].InputCheckpointID != task.NodeCheckpoints[review] {
			t.Fatalf("%s should consume %s checkpoint, run=%#v checkpoints=%#v", testNode, review, task.NodeRuns[testNode], task.NodeCheckpoints)
		}
		if !containsCheckpoint(task.NodeRuns["integrate"].InputCheckpointID, task.NodeCheckpoints[testNode]) {
			t.Fatalf("integrate should consume %s checkpoint, run=%#v checkpoints=%#v", testNode, task.NodeRuns["integrate"], task.NodeCheckpoints)
		}
	}
	if task.NodeRuns["final_review"].InputCheckpointID != task.NodeCheckpoints["integrate"] {
		t.Fatalf("final_review should consume integrate checkpoint")
	}
	if task.NodeRuns["summarize"].InputCheckpointID != task.NodeCheckpoints["final_review"] {
		t.Fatalf("summarize should consume final_review checkpoint")
	}
}

func writeReceptionistFullSoftwareDAG(t *testing.T, repo string) {
	t.Helper()
	pipelineDir := filepath.Join(repo, "pipelines")
	if err := os.MkdirAll(pipelineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pipelineDir, "software-watch-feature.yaml"), []byte(fullSoftwareDAGYAML()), 0644); err != nil {
		t.Fatal(err)
	}
}

func fullSoftwareDAGYAML() string {
	var b strings.Builder
	b.WriteString("name: \"software-watch-feature\"\nnodes:\n")
	writeSimpleNode(&b, "intake", "", "researcher")
	writeSimpleNode(&b, "repo_scan", "intake", "researcher")
	writeSimpleNode(&b, "plan", "repo_scan", "researcher")
	writeSimpleNode(&b, "task_split", "plan", "researcher")
	for _, name := range []string{"watcher", "runner", "cli"} {
		writeCodeNode(&b, name)
	}
	for _, name := range []string{"watcher", "runner", "cli"} {
		writeSimpleNode(&b, "review_"+name, "code_"+name, "reviewer")
	}
	for _, name := range []string{"watcher", "runner", "cli"} {
		writeSimpleNode(&b, "test_"+name, "review_"+name, "tester")
	}
	writeMultiDepNode(&b, "integrate", []string{"test_watcher", "test_runner", "test_cli"}, "synthesizer")
	writeSimpleNode(&b, "final_review", "integrate", "reviewer")
	writeSimpleNode(&b, "summarize", "final_review", "synthesizer")
	b.WriteString("edges: []\n")
	return b.String()
}

func writeCodeNode(b *strings.Builder, name string) {
	fmt.Fprintf(b, `  - id: code_%s
    depends_on: [task_split]
    worktree:
      enabled: true
      base_ref: main
      branch: agent-hub/test/full-code-%s
      verification_commands:
        - git status --short
      auto_merge: true
      cleanup: true
    task:
      id: code_%s
      goal: "code %s feature"
      agent:
        role: "coder"
        name: "Coder%s"
        tools: ["write_file"]
        max_retries: 1
`, name, name, name, name, strings.ToUpper(name[:1])+name[1:])
}

func writeSimpleNode(b *strings.Builder, id, dep, role string) {
	depends := ""
	if dep != "" {
		depends = fmt.Sprintf("    depends_on: [%s]\n", dep)
	}
	fmt.Fprintf(b, `  - id: %s
%s    task:
      id: %s
      goal: "%s"
      agent:
        role: "%s"
        name: "%s"
        max_retries: 1
`, id, depends, id, id, role, id)
}

func writeMultiDepNode(b *strings.Builder, id string, deps []string, role string) {
	fmt.Fprintf(b, `  - id: %s
    depends_on: [%s]
    task:
      id: %s
      goal: "%s"
      agent:
        role: "%s"
        name: "%s"
        max_retries: 1
`, id, strings.Join(deps, ", "), id, id, role, id)
}

func fullSoftwareNodeIDs() []string {
	return []string{
		"intake", "repo_scan", "plan", "task_split",
		"code_watcher", "code_runner", "code_cli",
		"review_watcher", "review_runner", "review_cli",
		"test_watcher", "test_runner", "test_cli",
		"integrate", "final_review", "summarize",
	}
}

func waitForFullSoftwareTaskStatus(t *testing.T, store *receptionistpolicy.WorkOrderStore, taskID int, status string) *workOrder {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		task, ok := store.Get(taskID)
		if ok && task.Status == status {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	task, _ := store.Get(taskID)
	t.Fatalf("full software task did not reach status %q, got %#v", status, task)
	return nil
}
