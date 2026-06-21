package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistStatusFileIncludesSkillRefsSummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	root := t.TempDir()
	writeTestSkill(t, root, "tdd", "Secret skill description should stay out", "Secret skill body should stay out.")
	t.Setenv("AGENT_HUB_SKILL_DIRS", root)
	roster := []types.AgentSpec{{
		Role: "coder",
		Skills: []types.SkillBinding{
			{Name: "tdd", Enabled: true},
			{Name: "missing-skill", Enabled: true, Required: true},
		},
	}, {
		Role:   "tester",
		Skills: []types.SkillBinding{{Name: "tdd", Enabled: true}},
	}, {
		Role:   "writer",
		Skills: []types.SkillBinding{{Name: "disabled-skill", Enabled: false}},
	}}
	hub := orchestrator.NewHub(staticRosterCoordinator{roster: roster}, orchestrator.NewDAGEngine())

	dir := t.TempDir()
	workOrders := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	statusPath := filepath.Join(dir, "status.json")
	writeWorkOrderStatusFileWithHub(hub, workOrders, nil, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	skillRefs := status.SkillRefs
	if skillRefs == nil || skillRefs.DeclaredSkills != 2 ||
		skillRefs.AgentsWithSkills != 2 ||
		skillRefs.RequiredSkills != 1 ||
		skillRefs.AvailableSkills != 1 ||
		skillRefs.UnavailableSkills != 1 ||
		skillRefs.RequiredUnavailable != 1 ||
		!skillRefs.SkillNamesRedacted ||
		!skillRefs.SkillBodiesRedacted ||
		skillRefs.Scope != "local_skill_boundary" {
		t.Fatalf("unexpected skill refs status: %#v\n%s", skillRefs, data)
	}
	raw := string(data)
	for _, forbidden := range []string{
		"tdd",
		"missing-skill",
		"disabled-skill",
		"coder",
		"tester",
		"writer",
		"Secret skill description",
		"Secret skill body",
		"SKILL.md",
		"cloud Skills store completed",
	} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("status JSON skill refs summary leaked detail %q:\n%s", forbidden, data)
		}
	}
}
