package worker

import (
	"context"

	"github.com/zhibibeibai-coder/agent-hub/internal/gitops"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
)

type workerCommandRunner struct {
	runner gitops.Runner
}

func newWorkerCommandRunner() workerCommandRunner {
	return workerCommandRunner{runner: gitops.ExecRunner{}}
}

func (r workerCommandRunner) Run(ctx context.Context, command string, workDir string) (harness.CommandResult, error) {
	runner := r.runner
	if runner == nil {
		runner = gitops.ExecRunner{}
	}
	result := runner.Shell(ctx, workDir, command)
	return harness.CommandResult{
		ExitCode: result.ExitCode,
		Stdout:   result.Stdout,
		Stderr:   result.Stderr,
	}, nil
}
