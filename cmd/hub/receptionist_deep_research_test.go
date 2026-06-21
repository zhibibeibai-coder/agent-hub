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

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type deepResearchHarness struct {
	mu             sync.Mutex
	started        map[string]time.Time
	finished       map[string]time.Time
	inputs         map[string]string
	activeResearch int
	peakResearch   int
}

func newDeepResearchHarness() *deepResearchHarness {
	return &deepResearchHarness{
		started:  make(map[string]time.Time),
		finished: make(map[string]time.Time),
		inputs:   make(map[string]string),
	}
}

func (h *deepResearchHarness) Name() string { return "deep-research-smoke" }

func (h *deepResearchHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	nodeID := input.Task.ID
	h.mu.Lock()
	h.started[nodeID] = time.Now()
	h.inputs[nodeID] = input.Task.Input
	h.mu.Unlock()

	if strings.HasPrefix(nodeID, "research_") {
		h.beginResearchNode()
		defer h.endResearchNode()
		time.Sleep(300 * time.Millisecond)
		if err := writeResearchArtifact(env.Workspace, "source-notes/"+nodeID+".md", "# Source notes for "+nodeID+"\n"); err != nil {
			return harness.Output{}, err
		}
		if err := writeResearchArtifact(env.Workspace, "materials/"+nodeID+".json", fmt.Sprintf("{\"node\":\"%s\"}\n", nodeID)); err != nil {
			return harness.Output{}, err
		}
	}
	if nodeID == "synthesize" {
		if !strings.Contains(input.Task.Input, "completed research_related_work") ||
			!strings.Contains(input.Task.Input, "completed research_methodology") ||
			!strings.Contains(input.Task.Input, "completed research_benchmarks") {
			return harness.Output{}, fmt.Errorf("synthesize did not receive all branch outputs: %s", input.Task.Input)
		}
		if err := writeResearchArtifact(env.Workspace, "report.md", "# Deep Research Report\n\nSynthesized findings.\n"); err != nil {
			return harness.Output{}, err
		}
		if err := writeResearchArtifact(env.Workspace, "materials/source-bundle.md", "# Material Bundle\n\nAll source notes.\n"); err != nil {
			return harness.Output{}, err
		}
	}

	h.mu.Lock()
	h.finished[nodeID] = time.Now()
	h.mu.Unlock()
	return harness.Output{Content: "completed " + nodeID, Model: "fake-research", TokensUsed: 7}, nil
}

func (h *deepResearchHarness) beginResearchNode() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.activeResearch++
	if h.activeResearch > h.peakResearch {
		h.peakResearch = h.activeResearch
	}
}

func (h *deepResearchHarness) endResearchNode() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.activeResearch--
}

func TestReceptionistApproveDeepResearchProducesReportBundleAndBranchCheckpoints(t *testing.T) {
	tmp := t.TempDir()
	writeReceptionistDeepResearchDAG(t, tmp)
	restoreCwd := chdirForReceptionistTest(t, tmp)
	defer restoreCwd()

	h := newDeepResearchHarness()
	pool := worker.NewPool([]orchestrator.Worker{
		worker.NewGoroutineWorker("goroutine-research", llm.NewClient(llm.Config{})),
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
	task := store.Create("research agent swarm architectures", tmp, receptionistpolicy.RouteDecision{
		TaskType: "deep-research",
		Route:    "dag:three-way-research",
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
	assertResearchBranchesOverlap(t, h)
	for _, nodeID := range []string{"research_related_work", "research_methodology", "research_benchmarks"} {
		if stored.NodeCheckpoints[nodeID] == "" {
			t.Fatalf("missing branch checkpoint for %s: %#v", nodeID, stored.NodeCheckpoints)
		}
		if len(stored.NodeArtifactRefs[nodeID]) != 2 {
			t.Fatalf("expected source notes and material artifact refs for %s, got %#v", nodeID, stored.NodeArtifactRefs[nodeID])
		}
	}
	synthesizeInput := stored.NodeRuns["synthesize"].InputCheckpointID
	for _, nodeID := range []string{"research_related_work", "research_methodology", "research_benchmarks"} {
		if !containsCheckpoint(synthesizeInput, stored.NodeCheckpoints[nodeID]) {
			t.Fatalf("synthesize should depend on %s checkpoint, input=%q checkpoints=%#v", nodeID, synthesizeInput, stored.NodeCheckpoints)
		}
	}
	if stored.Artifacts["synthesize/report.md"] == "" || stored.ArtifactRefs["synthesize/report.md"].SHA256 == "" {
		t.Fatalf("top-level markdown report artifact was not persisted: %#v %#v", stored.Artifacts, stored.ArtifactRefs)
	}
	if stored.Artifacts["synthesize/materials/source-bundle.md"] == "" || stored.ArtifactRefs["synthesize/materials/source-bundle.md"].SHA256 == "" {
		t.Fatalf("material bundle artifact was not persisted: %#v %#v", stored.Artifacts, stored.ArtifactRefs)
	}
	if stored.Result.FinalOutput != "completed synthesize" {
		t.Fatalf("expected synthesized final output, got %q", stored.Result.FinalOutput)
	}
	if !strings.Contains(shell.renderTaskSummary(task.ID), "top_artifacts=20") ||
		!strings.Contains(shell.renderTaskSummary(task.ID), "node_artifact_groups=8") {
		t.Fatalf("summary should show report/material evidence:\n%s", shell.renderTaskSummary(task.ID))
	}
}

func writeReceptionistDeepResearchDAG(t *testing.T, root string) {
	t.Helper()
	dagDir := filepath.Join(root, "pipelines", "dags")
	if err := os.MkdirAll(dagDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dagDir, "three-way-research.yaml"), []byte(deepResearchDAGYAML()), 0644); err != nil {
		t.Fatal(err)
	}
}

func deepResearchDAGYAML() string {
	return `name: "three-way-research"
nodes:
  - id: research_related_work
    task:
      id: research_related_work
      goal: "research related work"
      input: ""
      agent:
        name: "RelatedWorkResearcher"
        role: "researcher"
        system_prompt: "Collect source notes."
        tools: ["read_file"]
        max_retries: 1
  - id: research_methodology
    task:
      id: research_methodology
      goal: "research methodology"
      input: ""
      agent:
        name: "MethodologyResearcher"
        role: "researcher"
        system_prompt: "Collect method notes."
        tools: ["read_file"]
        max_retries: 1
  - id: research_benchmarks
    task:
      id: research_benchmarks
      goal: "research benchmarks"
      input: ""
      agent:
        name: "BenchmarkResearcher"
        role: "researcher"
        system_prompt: "Collect benchmark notes."
        tools: ["read_file"]
        max_retries: 1
  - id: synthesize
    depends_on: [research_related_work, research_methodology, research_benchmarks]
    task:
      id: synthesize
      goal: "write final markdown report"
      input: ""
      agent:
        name: "Synthesizer"
        role: "synthesizer"
        system_prompt: "Write a final report and material bundle."
        tools: ["read_file"]
        max_retries: 1
edges: []
`
}

func writeResearchArtifact(workspace, rel, content string) error {
	path := filepath.Join(workspace, "artifacts", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func assertResearchBranchesOverlap(t *testing.T, h *deepResearchHarness) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	branches := []string{"research_related_work", "research_methodology", "research_benchmarks"}
	for _, nodeID := range branches {
		if h.started[nodeID].IsZero() || h.finished[nodeID].IsZero() {
			t.Fatalf("missing timing for research branch %s: started=%#v finished=%#v", nodeID, h.started, h.finished)
		}
	}
	if h.peakResearch < 2 {
		t.Fatalf("research branches should overlap, peak=%d started=%#v finished=%#v", h.peakResearch, h.started, h.finished)
	}
}
