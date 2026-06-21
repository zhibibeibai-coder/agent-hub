package gitops

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
)

type CommandResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

type Runner interface {
	Git(ctx context.Context, dir string, args ...string) CommandResult
	Shell(ctx context.Context, dir, command string) CommandResult
}

type ExecRunner struct{}

func (ExecRunner) Git(ctx context.Context, dir string, args ...string) CommandResult {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	return runCommand(cmd)
}

func (ExecRunner) Shell(ctx context.Context, dir, command string) CommandResult {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	cmd.Dir = dir
	return runCommand(cmd)
}

func runCommand(cmd *exec.Cmd) CommandResult {
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := CommandResult{
		ExitCode: 0,
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
	}
	if err == nil {
		return result
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
	} else {
		result.ExitCode = -1
		if result.Stderr == "" {
			result.Stderr = err.Error()
		}
	}
	return result
}
