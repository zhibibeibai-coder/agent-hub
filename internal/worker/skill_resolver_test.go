package worker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestLocalSkillResolverMaterializesEnabledSkillDocs(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "research-helper")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(`---
name: research-helper
description: Focused research workflow.
---

# Research Helper

Use local evidence first, then summarize uncertainty.
`), 0644); err != nil {
		t.Fatal(err)
	}

	resolver := NewLocalSkillResolver([]string{root})
	contexts := resolver.ResolveSkills([]types.SkillBinding{
		{Name: "research-helper", Enabled: true},
		{Name: "disabled-skill", Enabled: false},
		{Name: "research-helper", Enabled: true},
	})

	if len(contexts) != 1 {
		t.Fatalf("expected one enabled unique skill context, got %#v", contexts)
	}
	got := contexts[0]
	if !got.Available || got.Name != "research-helper" {
		t.Fatalf("expected available research-helper context, got %#v", got)
	}
	if got.Description != "Focused research workflow." {
		t.Fatalf("unexpected description: %q", got.Description)
	}
	if !strings.Contains(got.Instructions, "Use local evidence first") {
		t.Fatalf("expected skill body in instructions, got %q", got.Instructions)
	}
	if got.Source == "" {
		t.Fatalf("expected source path to be recorded")
	}
}

func TestLocalSkillResolverReportsMissingSkillsWithoutFailOpen(t *testing.T) {
	resolver := NewLocalSkillResolver([]string{t.TempDir()})

	contexts := resolver.ResolveSkills([]types.SkillBinding{
		{Name: "missing-skill", Enabled: true},
	})

	if len(contexts) != 1 {
		t.Fatalf("expected one missing skill context, got %#v", contexts)
	}
	if contexts[0].Available {
		t.Fatalf("missing skill must not be marked available: %#v", contexts[0])
	}
	if !strings.Contains(contexts[0].Error, "SKILL.md not found") {
		t.Fatalf("expected missing skill reason, got %#v", contexts[0])
	}
}
