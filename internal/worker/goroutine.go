package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// GoroutineWorker executes tasks locally in a goroutine.
//
// Execution path:
//
//	w.harness != nil -> w.harness.Run(input, env)
//	w.harness == nil -> fail closed
type GoroutineWorker struct {
	name    string
	client  *llm.Client
	harness harness.Harness
	env     harness.Env
	launch  LaunchContract
}

// NewGoroutineWorker creates a goroutine worker. A formal harness must be bound
// before execution; no-harness direct LLM execution is disabled.
func NewGoroutineWorker(name string, client *llm.Client) *GoroutineWorker {
	return &GoroutineWorker{name: name, client: client}
}

// NewGoroutineWorkerWithHarness creates a goroutine worker with a harness.
func NewGoroutineWorkerWithHarness(name string, client *llm.Client, h harness.Harness) *GoroutineWorker {
	return &GoroutineWorker{name: name, client: client, harness: h}
}

// SetHarness injects a harness after construction.
func (w *GoroutineWorker) SetHarness(h harness.Harness) { w.harness = h }

// SetEnv configures the execution environment before dispatch.
func (w *GoroutineWorker) SetEnv(env harness.Env) { w.env = env }

// WithLaunch returns a per-dispatch clone so pooled workers do not share mutable state.
func (w *GoroutineWorker) WithLaunch(h harness.Harness, env harness.Env, launch LaunchContract) *GoroutineWorker {
	clone := *w
	clone.harness = h
	clone.env = env
	clone.launch = launch
	return &clone
}

func (w *GoroutineWorker) Name() string { return w.name }

func (w *GoroutineWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

// Execute routes to harness if available; missing harness fails closed.
func (w *GoroutineWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	if w.harness != nil {
		return w.executeViaHarness(ctx, spec)
	}
	return w.failMissingHarness(spec)
}

func (w *GoroutineWorker) executeViaHarness(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	start := time.Now()

	input := harness.Input{
		Task:         taskForExecution(spec),
		SystemPrompt: spec.Agent.SystemPrompt,
	}

	if w.env.Workspace == "" {
		w.env.Workspace = osTempDir()
	}

	output, err := w.harness.Run(ctx, input, w.env)
	if err != nil {
		return attachDiscoveredArtifacts(types.Result{
			TaskID:               spec.TaskID,
			Error:                err.Error(),
			Duration:             time.Since(start),
			SessionID:            spec.InputSessionID,
			CheckpointID:         spec.InputCheckpointID,
			WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
			Backend:              types.BackendGoroutine,
			Degraded:             true,
			FallbackReason:       "goroutine harness execution failed",
		}, w.launch), err
	}

	return attachDiscoveredArtifacts(types.Result{
		TaskID:               spec.TaskID,
		Output:               output.Content,
		Duration:             time.Since(start),
		Model:                orDefaultStr(output.Model, "harness: "+w.harness.Name()),
		Tokens:               output.TokensUsed,
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              types.BackendGoroutine,
		Degraded:             true,
		FallbackReason:       "executed in goroutine backend via launch contract",
	}, w.launch), nil
}

func (w *GoroutineWorker) failMissingHarness(spec types.ExecutionSpec) (types.Result, error) {
	start := time.Now()
	err := fmt.Errorf("goroutine worker harness unavailable")
	return attachDiscoveredArtifacts(types.Result{
		TaskID:               spec.TaskID,
		Error:                err.Error(),
		Duration:             time.Since(start),
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              types.BackendGoroutine,
		Degraded:             true,
		FallbackReason:       "goroutine worker harness unavailable; no-harness goroutine execution disabled",
	}, w.launch), err
}

func osTempDir() string { return "/tmp/agent-hub" }

func orDefaultStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

var _ orchestrator.Worker = (*GoroutineWorker)(nil)
