package worker

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type liveCubeSandboxSmokeConfig struct {
	apiURL     string
	apiKey     string
	templateID string
}

func loadLiveCubeSandboxSmokeConfig(t *testing.T, gateEnv string) liveCubeSandboxSmokeConfig {
	t.Helper()
	if os.Getenv(gateEnv) != "1" {
		t.Skipf("set %s=1 with CUBE_API_URL and CUBE_TEMPLATE_ID to run real CubeSandbox smoke", gateEnv)
	}
	cfg := liveCubeSandboxSmokeConfig{
		apiURL:     strings.TrimSpace(os.Getenv("CUBE_API_URL")),
		apiKey:     strings.TrimSpace(os.Getenv("CUBE_API_KEY")),
		templateID: strings.TrimSpace(os.Getenv("CUBE_TEMPLATE_ID")),
	}
	if cfg.apiKey == "" {
		cfg.apiKey = "dummy"
	}
	if cfg.apiURL == "" || cfg.templateID == "" {
		t.Skip("CUBE_API_URL and CUBE_TEMPLATE_ID are required for real CubeSandbox smoke")
	}
	return cfg
}

func (c liveCubeSandboxSmokeConfig) sandboxConfig() SandboxConfig {
	return SandboxConfig{APIURL: c.apiURL, APIKey: c.apiKey, TemplateID: c.templateID}
}

func liveSandboxNode(id string) *types.Node {
	return &types.Node{
		ID: id,
		Task: types.Task{
			ID:    id,
			Goal:  "run " + id + " in a live CubeSandbox",
			Agent: types.AgentSpec{Role: "researcher"},
		},
	}
}

type liveSandboxOverlapTracker struct {
	mu       sync.Mutex
	active   int
	peak     int
	started  int
	expected int
	ready    chan struct{}
	closed   bool
	windows  map[string]liveSandboxWindow
	handles  map[string]string
}

type liveSandboxWindow struct {
	start time.Time
	end   time.Time
}

func newLiveSandboxOverlapTracker(expected int) *liveSandboxOverlapTracker {
	return &liveSandboxOverlapTracker{
		expected: expected,
		ready:    make(chan struct{}),
		windows:  make(map[string]liveSandboxWindow),
		handles:  make(map[string]string),
	}
}

func (t *liveSandboxOverlapTracker) enter(ctx context.Context, nodeID string) error {
	t.mu.Lock()
	t.active++
	if t.active > t.peak {
		t.peak = t.active
	}
	t.started++
	t.windows[nodeID] = liveSandboxWindow{start: time.Now()}
	if t.started == t.expected && !t.closed {
		close(t.ready)
		t.closed = true
	}
	ready := t.ready
	t.mu.Unlock()

	select {
	case <-ready:
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

func (t *liveSandboxOverlapTracker) exit(nodeID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.active--
	window := t.windows[nodeID]
	window.end = time.Now()
	t.windows[nodeID] = window
}

func (t *liveSandboxOverlapTracker) peakConcurrency() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.peak
}

func (t *liveSandboxOverlapTracker) recordHandle(nodeID, sandboxID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handles[nodeID] = sandboxID
}

func (t *liveSandboxOverlapTracker) uniqueHandleCount() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	seen := make(map[string]bool, len(t.handles))
	for _, id := range t.handles {
		if id != "" {
			seen[id] = true
		}
	}
	return len(seen)
}

func (t *liveSandboxOverlapTracker) overlapped(a, b string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	left, leftOK := t.windows[a]
	right, rightOK := t.windows[b]
	if !leftOK || !rightOK || left.end.IsZero() || right.end.IsZero() {
		return false
	}
	return left.start.Before(right.end) && right.start.Before(left.end)
}

type liveSandboxBarrierHarness struct {
	tracker *liveSandboxOverlapTracker
}

func (h liveSandboxBarrierHarness) Name() string { return "live-sandbox-barrier" }

func (h liveSandboxBarrierHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	nodeID := input.Task.ID
	if err := h.tracker.enter(ctx, nodeID); err != nil {
		return harness.Output{}, err
	}
	defer h.tracker.exit(nodeID)

	if env.CommandRunner == nil {
		return harness.Output{}, fmt.Errorf("live sandbox command runner is required")
	}
	h.tracker.recordHandle(nodeID, liveSandboxHandleID(env.CommandRunner))
	result, err := env.CommandRunner.Run(ctx, liveSandboxBarrierCommand(nodeID), env.Workspace)
	if err != nil {
		return harness.Output{}, err
	}
	if result.ExitCode != 0 {
		return harness.Output{}, fmt.Errorf("live sandbox command failed: %s", result.Stderr)
	}
	if !strings.Contains(result.Stdout, "workspace=/workspace") || !strings.Contains(result.Stdout, "node="+nodeID) {
		return harness.Output{}, fmt.Errorf("unexpected live sandbox command output: %q", result.Stdout)
	}
	return harness.Output{Content: strings.TrimSpace(result.Stdout), Model: "live-cubesandbox", TokensUsed: 1}, nil
}

func liveSandboxHandleID(runner harness.CommandRunner) string {
	sandboxRunner, ok := runner.(sandboxCommandRunner)
	if !ok {
		return ""
	}
	handle, ok := sandboxRunner.handle.(*SandboxHandle)
	if !ok {
		return ""
	}
	return handle.ID
}

func liveSandboxBarrierCommand(nodeID string) string {
	return fmt.Sprintf("python3 -c %q", fmt.Sprintf(
		"import os, time; print('node=%s', flush=True); print('workspace='+os.getcwd(), flush=True); time.sleep(2); print('done', flush=True)",
		nodeID,
	))
}
