package orchestrator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type phase1RunContext struct {
	runID                string
	runSessionID         string
	baselineSessionID    string
	baselineCheckpointID string
	runWorkspaceRoot     string
	hostWorkspaceRoot    string
}

type RunOptions struct {
	HostWorkspaceRoot string
	RunWorkspaceRoot  string
}

func (h *Hub) initPhase1Run(goal string) (*phase1RunContext, error) {
	return h.initPhase1RunWithOptions(goal, RunOptions{})
}

func (h *Hub) initPhase1RunWithOptions(goal string, opts RunOptions) (*phase1RunContext, error) {
	hostWorkspace, err := resolveHostWorkspaceRoot(opts.HostWorkspaceRoot)
	if err != nil {
		return nil, err
	}
	runRoot, err := resolveRunWorkspaceRoot(goal, opts.RunWorkspaceRoot)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(runRoot, 0755); err != nil {
		return nil, fmt.Errorf("create run root: %w", err)
	}

	runSessionID := h.sessions.NewSession("coordinator", goal)
	baselineSID := h.sessions.NewSession("baseline", goal)

	wsID, err := h.engine.captureWorkspaceSnapshotInRoot(hostWorkspace, "baseline", runRoot)
	if err != nil {
		return nil, fmt.Errorf("create baseline workspace snapshot: %w", err)
	}

	ckptID, err := h.sessions.NewCheckpoint(baselineSID, &session.Checkpoint{
		SessionID:            baselineSID,
		WorkspaceSnapshotRef: wsID,
		Goal:                 goal,
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		SourceNodes:          []string{"baseline"},
		Context:              map[string]any{"run_root": runRoot},
		TaskResults:          map[string]string{},
	})
	if err != nil {
		return nil, err
	}

	h.sessions.Record(baselineSID, []types.Message{
		{Role: "system", Content: "Baseline checkpoint for run: " + goal},
	}, map[string]string{}, session.SessionMetrics{Success: true})
	h.sessions.Snapshot(baselineSID, "baseline")

	return &phase1RunContext{
		runID:                runSessionID,
		runSessionID:         runSessionID,
		baselineSessionID:    baselineSID,
		baselineCheckpointID: ckptID,
		runWorkspaceRoot:     runRoot,
		hostWorkspaceRoot:    hostWorkspace,
	}, nil
}

func resolveHostWorkspaceRoot(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve host workspace: %w", err)
		}
		path = cwd
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve host workspace %q: %w", path, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("resolve host workspace %q: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("host workspace is not a directory: %s", abs)
	}
	return abs, nil
}

func resolveRunWorkspaceRoot(goal, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return filepath.Join(os.TempDir(), "agent-hub-runs", sanitizeFilesystemName(goal)+"-"+time.Now().Format("20060102-150405")), nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve run workspace %q: %w", path, err)
	}
	return abs, nil
}

func sanitizeFilesystemName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "/", "-")
	s = strings.ReplaceAll(s, "\\", "-")
	s = strings.ReplaceAll(s, ":", "-")
	s = strings.ReplaceAll(s, "*", "-")
	s = strings.ReplaceAll(s, "?", "-")
	s = strings.ReplaceAll(s, "\"", "-")
	s = strings.ReplaceAll(s, "<", "-")
	s = strings.ReplaceAll(s, ">", "-")
	s = strings.ReplaceAll(s, "|", "-")
	if s == "" {
		return "run"
	}
	if len(s) > 48 {
		return s[:48]
	}
	return s
}
