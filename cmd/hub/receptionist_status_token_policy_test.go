package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistStatusFileIncludesTokenPolicySummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	shell := &receptionistShell{store: store}
	seedSwarmTokenPolicyEvidence(t, shell)

	statusPath := filepath.Join(t.TempDir(), "status.json")
	writeWorkOrderStatusFileWithHub(nil, store, nil, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	policy := status.TokenPolicy
	if policy == nil || policy.Decisions != 1 ||
		policy.ModelOverrides != 1 ||
		policy.CheckpointPreferences != 1 ||
		policy.SemanticReviewRetries != 1 ||
		policy.ReplacementSuggestions != 1 ||
		policy.UserFeedbackEvidence != 1 ||
		!policy.DetailsRedacted ||
		policy.Scope != "local_partial" {
		t.Fatalf("unexpected token policy status: %#v\n%s", policy, data)
	}
	summaryJSON, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		"lean-model",
		"expensive-model",
		"reuse_successful_role_checkpoint",
		"history selected lean-model",
		"too expensive for this role",
		"code",
		"complete_token_efficiency_engine=true",
	} {
		if strings.Contains(string(summaryJSON), forbidden) {
			t.Fatalf("token policy summary leaked detail %q:\n%s", forbidden, summaryJSON)
		}
	}
}
