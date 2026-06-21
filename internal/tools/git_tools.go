package tools

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// GitDiffTool runs git diff in the workspace. Read-only, no params exposed.
type GitDiffTool struct {
	Workspace string
}

func NewGitDiffTool(workspace string) *GitDiffTool {
	return &GitDiffTool{Workspace: workspace}
}

func (t *GitDiffTool) Name() string { return "git_diff" }

func (t *GitDiffTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "Optional: restrict diff to a specific file or directory",
			},
			"staged": map[string]any{
				"type":        "boolean",
				"description": "Optional: show staged changes (git diff --staged); default false",
			},
		},
	}
}

func (t *GitDiffTool) Call(ctx context.Context, args map[string]any) (string, error) {
	cmdArgs := []string{"diff", "--no-color"}

	if staged, _ := args["staged"].(bool); staged {
		cmdArgs = append(cmdArgs, "--staged")
	}

	if path, _ := args["path"].(string); path != "" {
		cmdArgs = append(cmdArgs, "--", path)
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", cmdArgs...)
	cmd.Dir = t.Workspace

	out, err := cmd.Output()
	if err != nil {
		// git diff exits 1 when there are no changes 鈥?that's not an error
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "(no changes)", nil
		}
		return "", fmt.Errorf("git_diff: %w", err)
	}

	result := string(out)
	if strings.TrimSpace(result) == "" {
		return "(no changes)", nil
	}

	// Cap output at ~12KB to avoid blowing up LLM context
	if len(result) > 12000 {
		result = result[:12000] + "\n... (diff truncated)"
	}
	return result, nil
}
