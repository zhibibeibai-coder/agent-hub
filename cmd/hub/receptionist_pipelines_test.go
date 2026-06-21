package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReceptionistPipelinesShowsDAGAndStageCatalog(t *testing.T) {
	shell := &receptionistShell{}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/pipelines") {
			t.Fatal("expected /pipelines to be handled")
		}
	})
	for _, want := range []string{
		"Local pipeline templates (3)",
		"path=pipelines/dags/three-way-research.yaml",
		"kind=dag",
		"nodes=4",
		"parallel_roots=3",
		"merge_nodes=1",
		"retry_policy_entries=4",
		"retry_budget=7",
		"roles=researcher,synthesizer",
		"path=pipelines/software-watch-feature.yaml",
		"name=software-watch-feature",
		"worktree_nodes=3",
		"auto_merge_nodes=3",
		"verification_commands=3",
		"retry_policy_entries=15",
		"retry_budget=33",
		"roles=coder,researcher,reviewer,synthesizer,tester",
		"path=pipelines/science-paper.yaml",
		"kind=stage_pipeline",
		"stages=6",
		"gates=auto_review,none",
		"retry_policy_entries=6",
		"retry_budget=18",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("pipeline catalog missing %q:\n%s", want, out)
		}
	}
}

func TestPipelineCatalogRootResolvesFromPackageSubdirectory(t *testing.T) {
	root := t.TempDir()
	pipelineRoot := filepath.Join(root, "pipelines")
	if err := os.MkdirAll(filepath.Join(root, "cmd", "hub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pipelineRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pipelineRoot, "demo.yaml"), []byte(`name: demo
nodes:
  - id: first
    task:
      agent:
        role: researcher
`), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if err := os.Chdir(filepath.Join(root, "cmd", "hub")); err != nil {
		t.Fatal(err)
	}

	entries, err := loadPipelineCatalog(resolvePipelineCatalogRoot())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Path != "pipelines/demo.yaml" || entries[0].NodeCount != 1 {
		t.Fatalf("expected repo-relative pipeline catalog from package cwd, got %#v", entries)
	}
}

func TestSciencePaperPipelineTemplateUsesCredibilityFirstReviewPrompt(t *testing.T) {
	path := filepath.Join(resolvePipelineCatalogRoot(), "science-paper.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	template := string(data)
	for _, want := range []string{
		"Source Coverage",
		"Contract Completeness",
		"Experiment Reproducibility",
		"Statistical Validity",
		"Evidence Alignment",
		"Failure Honesty",
		"Paper Structure",
		"OVERALL SCORE: X/35",
	} {
		if !strings.Contains(template, want) {
			t.Fatalf("science paper template missing %q:\n%s", want, template)
		}
	}
	for _, old := range []string{"Novelty/Technical Quality/Clarity/Completeness/Reproducibility", "X/25"} {
		if strings.Contains(template, old) {
			t.Fatalf("science paper template should not contain old rubric %q:\n%s", old, template)
		}
	}
}

func TestReceptionistHelpShowsPipelinesCommand(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/pipelines") {
		t.Fatalf("help should advertise /pipelines:\n%s", shell.renderHelp())
	}
}
