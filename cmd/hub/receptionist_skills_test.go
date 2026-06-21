package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistSkillsShowsDeclaredSkillAvailability(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "tdd", "Test-driven helper", "Use red, green, refactor.")
	t.Setenv("AGENT_HUB_SKILL_DIRS", root)

	hub := orchestrator.NewHub(rosterCoordinator{roster: []types.AgentSpec{
		{Role: "coder", Skills: []types.SkillBinding{
			{Name: "tdd", Enabled: true},
			{Name: "missing-skill", Enabled: true, Required: true},
		}},
		{Role: "tester", Skills: []types.SkillBinding{{Name: "tdd", Enabled: true}}},
	}}, orchestrator.NewDAGEngine())
	shell := &receptionistShell{hub: hub}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/skills") {
			t.Fatal("expected /skills to be handled")
		}
	})
	for _, want := range []string{
		"Coordinator declared skills (2)",
		"skill=tdd",
		"declared_by=coder,tester",
		"status=available",
		"SKILL.md",
		"description=Test-driven helper",
		"skill=missing-skill",
		"required=true",
		"status=unavailable",
		"error=SKILL.md not found",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("skills output missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistSkillsExplainsMissingRoster(t *testing.T) {
	shell := &receptionistShell{hub: orchestrator.NewHub(nil, orchestrator.NewDAGEngine())}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/skills") {
			t.Fatal("expected /skills to be handled")
		}
	})
	if !strings.Contains(out, "Coordinator roster is empty or not configured") {
		t.Fatalf("missing roster should be clear:\n%s", out)
	}
}

func TestReceptionistHelpShowsSkillsCommand(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/skills") {
		t.Fatalf("help should advertise /skills:\n%s", shell.renderHelp())
	}
}

func writeTestSkill(t *testing.T, root, name, description, body string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: " + name + "\ndescription: " + description + "\n---\n\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

type rosterCoordinator struct {
	roster []types.AgentSpec
}

func (c rosterCoordinator) Decompose(context.Context, string) (*types.DAG, error) {
	return &types.DAG{Name: "unused"}, nil
}

func (c rosterCoordinator) Roster() []types.AgentSpec {
	return append([]types.AgentSpec(nil), c.roster...)
}
