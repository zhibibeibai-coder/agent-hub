package watchrunner

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/watcher"
)

func TestLoadDAGFromYAMLSoftwareWatchUsesTesterRoleForTestNodes(t *testing.T) {
	dag, err := LoadDAGFromYAML(filepath.Join("..", "..", "pipelines", "software-watch-feature.yaml"))
	if err != nil {
		t.Fatalf("LoadDAGFromYAML returned error: %v", err)
	}

	wantTester := map[string]bool{
		"test_watcher": true,
		"test_runner":  true,
		"test_cli":     true,
	}
	seen := map[string]bool{}
	for _, node := range dag.Nodes {
		if !wantTester[node.ID] {
			continue
		}
		seen[node.ID] = true
		if node.Task.Agent.Role != "tester" {
			t.Fatalf("node %s should use tester role, got %q", node.ID, node.Task.Agent.Role)
		}
	}
	for nodeID := range wantTester {
		if !seen[nodeID] {
			t.Fatalf("expected test node %s to be present", nodeID)
		}
	}
}

func TestLoadDAGFromYAMLSoftwareWatchCarriesWorktreePolicyForCodeNodes(t *testing.T) {
	dag, err := LoadDAGFromYAML(filepath.Join("..", "..", "pipelines", "software-watch-feature.yaml"))
	if err != nil {
		t.Fatalf("LoadDAGFromYAML returned error: %v", err)
	}

	wantCode := map[string]string{
		"code_watcher": "agent-hub/software-watch/code-watcher",
		"code_runner":  "agent-hub/software-watch/code-runner",
		"code_cli":     "agent-hub/software-watch/code-cli",
	}
	seen := map[string]bool{}
	for _, node := range dag.Nodes {
		branch, ok := wantCode[node.ID]
		if !ok {
			continue
		}
		seen[node.ID] = true
		if !node.Worktree.Enabled || !node.Worktree.AutoMerge || !node.Worktree.Cleanup {
			t.Fatalf("node %s should enable clean auto-merge worktree policy, got %#v", node.ID, node.Worktree)
		}
		if node.Worktree.Branch != branch || node.Worktree.BaseRef != "main" {
			t.Fatalf("node %s has wrong worktree branch/base: %#v", node.ID, node.Worktree)
		}
		if !strings.Contains(node.Worktree.Branch, strings.ReplaceAll(node.ID, "_", "-")) {
			t.Fatalf("node %s branch should include node name, got %q", node.ID, node.Worktree.Branch)
		}
		if len(node.Worktree.VerificationCommands) == 0 || strings.TrimSpace(node.Worktree.VerificationCommands[0]) == "" {
			t.Fatalf("node %s must have verification commands for auto-merge", node.ID)
		}
	}
	for nodeID := range wantCode {
		if !seen[nodeID] {
			t.Fatalf("expected code node %s to be present", nodeID)
		}
	}
}

func TestRunnerStopsWhenWatcherChannelCloses(t *testing.T) {
	oldWatchEvents := watchEvents
	defer func() { watchEvents = oldWatchEvents }()

	closed := make(chan watcher.Event)
	close(closed)
	watchEvents = func(ctx context.Context, opts watcher.Options) (<-chan watcher.Event, error) {
		return closed, nil
	}

	root := t.TempDir()
	done := make(chan error, 1)
	go func() {
		done <- NewRunner(nil).Run(context.Background(), watcher.Options{Root: root}, "unused.yaml")
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("runner did not stop after watcher channel closed")
	}
}
