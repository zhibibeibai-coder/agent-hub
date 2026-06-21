package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestBuildPaperArtifactBundleProducesStrictAcceptanceArtifacts(t *testing.T) {
	tmp := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	engine := &Engine{}
	result := &PipelineResult{
		StageOutput: map[string]string{
			"research": "prior research context",
			"write":    "draft paper",
		},
	}
	bundle, err := engine.BuildPaperArtifactBundle(context.Background(), "generate a paper comparing AdamW vs SGD with experiments", result)
	if err != nil {
		t.Fatalf("BuildPaperArtifactBundle returned error: %v", err)
	}

	required := []string{
		"paper",
		"experiment_raw",
		"experiment_summary",
		"architecture_diagram",
		"score_report",
		"architecture_audit",
		"experiment_script",
	}
	for _, name := range required {
		path := bundle.Artifacts[name]
		if path == "" {
			t.Fatalf("missing artifact ref %q", name)
		}
		if _, err := os.Stat(filepath.Clean(path)); err != nil {
			t.Fatalf("artifact %q not written at %q: %v", name, path, err)
		}
		if !bundle.Acceptance.RequiredArtifacts[name] {
			t.Fatalf("artifact %q was not marked present", name)
		}
		ref := bundle.ArtifactRefs[name]
		if ref.Backend != "file" || ref.Ref == "" || ref.LocalPath == "" || ref.SHA256 == "" {
			t.Fatalf("artifact %q missing structured file ref, got %#v", name, ref)
		}
		if ref.LocalPath != filepath.Clean(path) {
			t.Fatalf("artifact %q structured local path mismatch: ref=%#v path=%q", name, ref, path)
		}
	}

	if !bundle.Acceptance.Passed {
		t.Fatalf("expected acceptance to pass, got %#v", bundle.Acceptance)
	}
	if bundle.Acceptance.Score < paperPassScore {
		t.Fatalf("expected score >= %d, got %d", paperPassScore, bundle.Acceptance.Score)
	}
	if bundle.Acceptance.ReproducibilityScore < paperPassReproScore {
		t.Fatalf("expected reproducibility >= %d, got %d", paperPassReproScore, bundle.Acceptance.ReproducibilityScore)
	}

	script, err := os.ReadFile(bundle.Artifacts["experiment_script"])
	if err != nil {
		t.Fatalf("read experiment script: %v", err)
	}
	if !strings.Contains(string(script), "csv.DictWriter") {
		t.Fatalf("experiment script should write canonical CSV output, got:\n%s", script)
	}

	rows, err := readExperimentCSV(bundle.Artifacts["experiment_raw"])
	if err != nil {
		t.Fatalf("read generated experiment CSV: %v", err)
	}
	if len(rows) < 6 {
		t.Fatalf("expected at least 6 experiment rows, got %d", len(rows))
	}
	methods := map[string]bool{}
	for _, row := range rows {
		methods[row.Method] = true
	}
	if !methods["AdamW"] || !methods["SGD"] {
		t.Fatalf("expected generated rows for AdamW and SGD, got methods %#v", methods)
	}

	summary, err := readExperimentSummary(bundle.Artifacts["experiment_summary"])
	if err != nil {
		t.Fatalf("read generated experiment summary: %v", err)
	}
	if summary.Winner == "" || summary.MeanAccuracyGain <= 0 || summary.MeanF1Gain <= 0 {
		t.Fatalf("expected positive local experiment summary, got %#v", summary)
	}
	if !strings.Contains(bundle.PaperMarkdown, "experiment-results.csv") || !strings.Contains(bundle.PaperMarkdown, "experiment-summary.json") {
		t.Fatalf("paper should cite local experiment artifacts")
	}
}

func TestBuildPaperArtifactBundleProducesV1ResearchPackage(t *testing.T) {
	tmp := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	engine := &Engine{}
	result := &PipelineResult{
		StageOutput: map[string]string{
			"research": "prior research context with source coverage notes",
			"write":    "draft paper",
		},
	}
	bundle, err := engine.BuildPaperArtifactBundle(context.Background(), "generate a social science paper studying reminder timing with causal statistics and local experiments", result)
	if err != nil {
		t.Fatalf("BuildPaperArtifactBundle returned error: %v", err)
	}

	required := map[string]string{
		"research_contract":    "research-contract.md",
		"literature_review":    "literature-review.md",
		"experiment_plan":      "experiment-plan.md",
		"experiment_script":    "run_experiment.py",
		"results_raw":          "results/experiment-results.csv",
		"results_summary":      "results/experiment-summary.json",
		"architecture_diagram": "architecture.mmd",
		"paper_draft":          "paper-draft.md",
		"quality_report":       "quality-report.md",
	}
	for name, suffix := range required {
		path := bundle.Artifacts[name]
		if path == "" {
			t.Fatalf("missing V1 research package artifact %q", name)
		}
		if !strings.HasSuffix(filepath.ToSlash(path), suffix) {
			t.Fatalf("artifact %q should use file %q, got %q", name, suffix, path)
		}
		if _, err := os.Stat(filepath.Clean(path)); err != nil {
			t.Fatalf("artifact %q not written at %q: %v", name, path, err)
		}
		if !bundle.Acceptance.RequiredArtifacts[name] {
			t.Fatalf("artifact %q was not marked present", name)
		}
		ref := bundle.ArtifactRefs[name]
		if ref.Backend != "file" || ref.Ref == "" || ref.LocalPath == "" || ref.SHA256 == "" {
			t.Fatalf("artifact %q missing structured file ref, got %#v", name, ref)
		}
	}

	contract, err := os.ReadFile(bundle.Artifacts["research_contract"])
	if err != nil {
		t.Fatalf("read research contract: %v", err)
	}
	if !strings.Contains(string(contract), "PI approval") || !strings.Contains(string(contract), "Research Contract") {
		t.Fatalf("research contract should expose PI approval boundary:\n%s", contract)
	}
	literature, err := os.ReadFile(bundle.Artifacts["literature_review"])
	if err != nil {
		t.Fatalf("read literature review: %v", err)
	}
	if !strings.Contains(string(literature), "source coverage") {
		t.Fatalf("literature review should preserve research-stage source coverage notes:\n%s", literature)
	}
	quality, err := os.ReadFile(bundle.Artifacts["quality_report"])
	if err != nil {
		t.Fatalf("read quality report: %v", err)
	}
	for _, want := range []string{"Evidence Alignment", "Failure Honesty", "Experiment Reproducibility"} {
		if !strings.Contains(string(quality), want) {
			t.Fatalf("quality report missing %q:\n%s", want, quality)
		}
	}
}

func TestBuildPaperArtifactBundleUsesCredibilityFirstRubric(t *testing.T) {
	tmp := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	engine := &Engine{}
	result := &PipelineResult{
		StageOutput: map[string]string{
			"research": "source coverage includes controlled local evidence and explicit limits",
			"write":    "draft paper",
		},
	}
	bundle, err := engine.BuildPaperArtifactBundle(context.Background(), "generate a complex systems paper with simulation experiments", result)
	if err != nil {
		t.Fatalf("BuildPaperArtifactBundle returned error: %v", err)
	}

	wantRubric := []string{
		"Source Coverage",
		"Contract Completeness",
		"Experiment Reproducibility",
		"Statistical Validity",
		"Evidence Alignment",
		"Failure Honesty",
		"Paper Structure",
	}
	for _, key := range wantRubric {
		if _, ok := bundle.Acceptance.Rubric[key]; !ok {
			t.Fatalf("credibility rubric missing key %q: %#v", key, bundle.Acceptance.Rubric)
		}
	}
	oldRubric := []string{"Novelty", "TechnicalQuality", "Clarity", "Completeness", "Reproducibility"}
	for _, key := range oldRubric {
		if _, ok := bundle.Acceptance.Rubric[key]; ok {
			t.Fatalf("old publication-style rubric key %q should not be present: %#v", key, bundle.Acceptance.Rubric)
		}
	}

	scoreReport, err := os.ReadFile(bundle.Artifacts["score_report"])
	if err != nil {
		t.Fatalf("read score report: %v", err)
	}
	report := string(scoreReport)
	for _, key := range wantRubric {
		if !strings.Contains(report, "- "+key+":") {
			t.Fatalf("score report missing credibility rubric line for %q:\n%s", key, report)
		}
	}
	for _, oldLine := range []string{"- Novelty:", "- Technical Quality:", "- Clarity:", "- Completeness:", "- Reproducibility:"} {
		if strings.Contains(report, oldLine) {
			t.Fatalf("score report should not contain old rubric line %q:\n%s", oldLine, report)
		}
	}
}

func TestPipelineResultAbsorbsRunResultWithStrictStageNamespace(t *testing.T) {
	result := &PipelineResult{
		NodeOutput:          map[string]string{},
		NodeRuns:            map[string]orchestrator.NodeRunRecord{},
		NodeCheckpoints:     map[string]string{},
		NodeSessions:        map[string]string{},
		NodeBackends:        map[string]types.BackendType{},
		NodeArtifacts:       map[string]map[string]string{},
		NodeArtifactRefs:    map[string]map[string]types.ArtifactRef{},
		NodeMemoryProposals: map[string][]types.MemoryProposal{},
		Artifacts:           map[string]string{},
		ArtifactRefs:        map[string]types.ArtifactRef{},
	}
	run := &orchestrator.RunResult{
		RunID:                "run-write-1",
		SessionID:            "session-run",
		BaselineCheckpointID: "ckpt-base",
		NodeOutput:           map[string]string{"experiment": "done"},
		NodeRuns: map[string]orchestrator.NodeRunRecord{"experiment": {
			RunID:               "run-write-1",
			NodeID:              "experiment",
			TaskID:              "task-exp",
			AgentRole:           "experimenter",
			WorkerName:          "sandbox-worker",
			Status:              "completed",
			Backend:             types.BackendSandbox,
			RequireSandbox:      true,
			InputCheckpointID:   "ckpt-base",
			OutputCheckpointID:  "ckpt-exp",
			Success:             true,
			ArtifactCount:       1,
			MemoryProposalCount: 1,
		}},
		NodeCheckpoints: map[string]string{"experiment": "ckpt-exp"},
		NodeSessions:    map[string]string{"experiment": "session-exp"},
		NodeBackends:    map[string]types.BackendType{"experiment": types.BackendSandbox},
		NodeArtifacts:   map[string]map[string]string{"experiment": {"raw": "outputs/raw.csv"}},
		NodeArtifactRefs: map[string]map[string]types.ArtifactRef{"experiment": {"raw": {
			Name:         "raw",
			Namespace:    "experiment",
			RelativePath: "raw.csv",
			Backend:      "file",
			Ref:          "file:outputs/raw.csv",
			LocalPath:    "outputs/raw.csv",
			SHA256:       "abc123",
		}}},
		NodeMemoryProposals: map[string][]types.MemoryProposal{"experiment": {{
			Kind:           "pattern",
			ContentSummary: "proposal-only memory",
			WhyReusable:    "tests memory governance refs",
		}}},
		MemoryReviews: []types.MemoryReviewResult{{
			ProposalID: "memprop-1",
			Approved:   true,
			Reason:     "approved",
			MemoryID:   "mem-1",
		}},
		Artifacts: map[string]string{"paper": "outputs/paper.md"},
		ArtifactRefs: map[string]types.ArtifactRef{"paper": {
			Name:         "paper",
			Namespace:    "paper_artifacts",
			RelativePath: "paper.md",
			Backend:      "file",
			Ref:          "file:outputs/paper.md",
			LocalPath:    "outputs/paper.md",
			SHA256:       "def456",
		}},
	}

	if err := result.absorbRunResult("write", 0, run); err != nil {
		t.Fatalf("absorbRunResult returned error: %v", err)
	}
	if result.RunID != "run-write-1" {
		t.Fatalf("pipeline run id was not preserved from DAG run: %#v", result)
	}
	if result.NodeCheckpoints["write/experiment"] != "ckpt-exp" ||
		result.NodeCheckpoints["write/_baseline"] != "ckpt-base" ||
		result.NodeSessions["write/_run"] != "session-run" ||
		result.NodeBackends["write/experiment"] != types.BackendSandbox {
		t.Fatalf("stage namespace refs were not merged: %#v", result)
	}
	if result.NodeArtifacts["write/experiment"]["raw"] != "outputs/raw.csv" {
		t.Fatalf("node artifacts were not merged: %#v", result.NodeArtifacts)
	}
	nodeRun := result.NodeRuns["write/experiment"]
	if nodeRun.RunID != "run-write-1" ||
		nodeRun.NodeID != "write/experiment" ||
		nodeRun.WorkerName != "sandbox-worker" ||
		!nodeRun.RequireSandbox ||
		nodeRun.OutputCheckpointID != "ckpt-exp" ||
		nodeRun.ArtifactCount != 1 ||
		nodeRun.MemoryProposalCount != 1 {
		t.Fatalf("node run ledger was not strictly stage-namespaced: %#v", result.NodeRuns)
	}
	nodeRef := result.NodeArtifactRefs["write/experiment"]["raw"]
	if nodeRef.Backend != "file" || nodeRef.Namespace != "write/experiment" || nodeRef.Name != "raw" || nodeRef.SHA256 != "abc123" {
		t.Fatalf("node artifact refs were not strictly stage-namespaced: %#v", result.NodeArtifactRefs)
	}
	if len(result.NodeMemoryProposals["write/experiment"]) != 1 || len(result.MemoryReviews) != 1 {
		t.Fatalf("memory proposal/review refs were not merged: %#v %#v", result.NodeMemoryProposals, result.MemoryReviews)
	}
	if result.Artifacts["write/paper"] != "outputs/paper.md" {
		t.Fatalf("artifact refs were not stage-namespaced: %#v", result.Artifacts)
	}
	topRef := result.ArtifactRefs["write/paper"]
	if topRef.Backend != "file" || topRef.Name != "write/paper" || topRef.Namespace != "write/paper_artifacts" || topRef.SHA256 != "def456" {
		t.Fatalf("top-level artifact refs were not strictly stage-namespaced: %#v", result.ArtifactRefs)
	}
}

func TestPipelineResultAbsorbRunResultReportsNamespaceConflict(t *testing.T) {
	result := &PipelineResult{
		NodeOutput: map[string]string{"write/experiment": "old"},
	}
	err := result.absorbRunResult("write", 0, &orchestrator.RunResult{
		NodeOutput: map[string]string{"experiment": "new"},
	})
	if err == nil || !strings.Contains(err.Error(), "pipeline namespace conflict") {
		t.Fatalf("expected namespace conflict, got %v", err)
	}
}

func TestPipelineResultAbsorbRunResultReportsStructuredArtifactRefConflict(t *testing.T) {
	result := &PipelineResult{
		NodeOutput:          map[string]string{},
		NodeRuns:            map[string]orchestrator.NodeRunRecord{},
		NodeCheckpoints:     map[string]string{},
		NodeSessions:        map[string]string{},
		NodeBackends:        map[string]types.BackendType{},
		NodeArtifacts:       map[string]map[string]string{},
		NodeArtifactRefs:    map[string]map[string]types.ArtifactRef{},
		NodeMemoryProposals: map[string][]types.MemoryProposal{},
		Artifacts:           map[string]string{},
		ArtifactRefs: map[string]types.ArtifactRef{"write/paper": {
			Name:      "write/paper",
			Namespace: "write/paper_artifacts",
			Backend:   "file",
			Ref:       "file:old-paper.md",
			LocalPath: "old-paper.md",
			SHA256:    "old",
		}},
	}

	err := result.absorbRunResult("write", 0, &orchestrator.RunResult{
		ArtifactRefs: map[string]types.ArtifactRef{"paper": {
			Name:      "paper",
			Namespace: "paper_artifacts",
			Backend:   "file",
			Ref:       "file:new-paper.md",
			LocalPath: "new-paper.md",
			SHA256:    "new",
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "pipeline namespace conflict") {
		t.Fatalf("expected structured artifact ref namespace conflict, got %v", err)
	}
}

func TestPipelineResultAbsorbRunResultReportsNodeRunConflict(t *testing.T) {
	result := &PipelineResult{
		NodeOutput:          map[string]string{},
		NodeRuns:            map[string]orchestrator.NodeRunRecord{"write/experiment": {NodeID: "write/experiment", WorkerName: "old", Status: "completed"}},
		NodeCheckpoints:     map[string]string{},
		NodeSessions:        map[string]string{},
		NodeBackends:        map[string]types.BackendType{},
		NodeArtifacts:       map[string]map[string]string{},
		NodeArtifactRefs:    map[string]map[string]types.ArtifactRef{},
		NodeMemoryProposals: map[string][]types.MemoryProposal{},
		Artifacts:           map[string]string{},
		ArtifactRefs:        map[string]types.ArtifactRef{},
	}

	err := result.absorbRunResult("write", 0, &orchestrator.RunResult{
		NodeRuns: map[string]orchestrator.NodeRunRecord{"experiment": {NodeID: "experiment", WorkerName: "new", Status: "completed"}},
	})
	if err == nil || !strings.Contains(err.Error(), "pipeline namespace conflict") {
		t.Fatalf("expected node run namespace conflict, got %v", err)
	}
}
