package worker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRegistryHeartbeatLauncherRejectsSandboxProvisioningClaim(t *testing.T) {
	path := filepath.Join(t.TempDir(), "worker-registry.json")
	launcher := NewRegistryHeartbeatLauncher(path)

	err := launcher.LaunchWorker(context.Background(), WorkerLaunchRequest{
		ID:      "req-sandbox",
		NodeID:  "sandbox_node",
		Backend: types.BackendSandbox,
	})

	if err == nil || !strings.Contains(err.Error(), "only supports goroutine") {
		t.Fatalf("expected sandbox launch request to be rejected, got %v", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("sandbox rejection must not write registry heartbeat, stat=%v", statErr)
	}
}

func TestRegistryHeartbeatLauncherKeepsRepeatedLaunchRequestsDistinct(t *testing.T) {
	path := filepath.Join(t.TempDir(), "worker-registry.json")
	launcher := NewRegistryHeartbeatLauncher(path)

	for _, id := range []string{"req-code-a-1", "req-code-a-2"} {
		if err := launcher.LaunchWorker(context.Background(), WorkerLaunchRequest{
			ID:      id,
			NodeID:  "code_a",
			Backend: types.BackendGoroutine,
		}); err != nil {
			t.Fatalf("launch %s: %v", id, err)
		}
	}

	doc := readRegistryDoc(t, path)
	if len(doc.Workers) != 2 {
		t.Fatalf("expected repeated launch requests to register distinct workers, got %#v", doc.Workers)
	}
	if doc.Workers[0].Name == doc.Workers[1].Name {
		t.Fatalf("repeated launch requests must not share worker name: %#v", doc.Workers)
	}
	for _, worker := range doc.Workers {
		if !strings.Contains(worker.Name, "code_a") || !strings.Contains(worker.Name, "goroutine") {
			t.Fatalf("worker name should retain safe launch context, got %#v", worker)
		}
	}
}
