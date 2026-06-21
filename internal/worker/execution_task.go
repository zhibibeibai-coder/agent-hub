package worker

import "github.com/zhibibeibai-coder/agent-hub/internal/types"

func taskForExecution(spec types.ExecutionSpec) types.Task {
	task := spec.Task
	if spec.Input != "" {
		task.Input = spec.Input
	}
	if len(spec.MergedContext) > 0 {
		task.Context = cloneAnyMap(spec.MergedContext)
	}
	return task
}

func cloneAnyMap(src map[string]any) map[string]any {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
