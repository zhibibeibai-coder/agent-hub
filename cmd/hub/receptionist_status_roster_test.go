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

func TestReceptionistStatusFileIncludesAgentRosterSummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	roster := []types.AgentSpec{{
		Role:         "coder",
		Name:         "Secret Coder",
		SystemPrompt: "secret coding prompt should stay out",
		Model:        "secret-model",
		Tools:        []string{"read_file", "write_file", "secret_tool"},
		Skills: []types.SkillBinding{
			{Name: "tdd", Enabled: true, Required: true},
			{Name: "secret-skill", Enabled: true},
		},
		MCPServers: []types.MCPServerBinding{{
			Name:     "secret-mcp",
			Command:  "secret-command",
			Args:     []string{"--auth-value", "sensitive-arg-value"},
			Env:      map[string]string{"AUTH_VALUE": "sensitive-env-value"},
			Enabled:  true,
			Required: true,
		}},
	}, {
		Role:         "mystery",
		Name:         "Mystery",
		SystemPrompt: "unregistered role should stay out",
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
	rosterStatus := status.AgentRoster
	if rosterStatus == nil || rosterStatus.Agents != 2 || rosterStatus.MaxRoster != 20 ||
		rosterStatus.RosterContract != "ok" || rosterStatus.Prompted != 2 ||
		rosterStatus.FixedModel != 1 || rosterStatus.ToolBindings != 3 ||
		rosterStatus.UniqueTools != 3 || rosterStatus.SkillBindings != 2 ||
		rosterStatus.RequiredSkills != 1 || rosterStatus.UniqueSkills != 2 ||
		rosterStatus.MCPBindings != 1 || rosterStatus.RequiredMCP != 1 ||
		rosterStatus.UniqueMCP != 1 || rosterStatus.FormalHarnesses != 1 ||
		rosterStatus.MissingHarnesses != 1 || rosterStatus.CapabilityProfiles != 1 {
		t.Fatalf("unexpected agent roster status: %#v\n%s", rosterStatus, data)
	}
	raw := string(data)
	for _, forbidden := range []string{
		"Secret Coder",
		"secret coding prompt",
		"secret-model",
		"read_file",
		"secret_tool",
		"secret-skill",
		"secret-mcp",
		"secret-command",
		"--auth-value",
		"AUTH_VALUE",
		"sensitive-arg-value",
		"sensitive-env-value",
	} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("status JSON agent roster summary leaked detail %q:\n%s", forbidden, data)
		}
	}
}
