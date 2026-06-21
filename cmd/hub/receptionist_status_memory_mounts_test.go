package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistStatusFileIncludesMemoryMountSummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := mm.CreateStore("approved facts", "memory content should stay out")
	if err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	attachMemoryStoreToCheckpoint(t, hub.SessionStore(), store.ID, "researcher")
	sessionID := hub.SessionStore().NewSession("coder", "state-only missing memory")
	if err := hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: "state-only memory content should stay out"},
	}, nil, session.SessionMetrics{Success: true}); err != nil {
		t.Fatal(err)
	}
	hub.SessionStore().GetNode(sessionID).State.MemoryIDs = []string{"missing|state\nstore"}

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
	mounts := status.MemoryMounts
	if mounts == nil || mounts.Stores != 1 || mounts.MountedCheckpoints != 1 ||
		mounts.MountedSessions != 2 || mounts.MountedAgents != 2 ||
		mounts.UnconfiguredRefs != 1 || !mounts.VaultRefsRedacted {
		t.Fatalf("unexpected memory mount status: %#v\n%s", mounts, data)
	}
	raw := string(data)
	for _, forbidden := range []string{store.ID, "missing|state", "memory content should stay out"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("status JSON memory summary leaked detail %q:\n%s", forbidden, data)
		}
	}
}
