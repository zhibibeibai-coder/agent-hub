package receptionist

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/pipeline"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"gopkg.in/yaml.v3"
)

const DefaultWorkOrderHeartbeatInterval = 30 * time.Second

type WorkOrderEvent struct {
	TaskID  int
	Status  string
	Summary string
	Err     error
}

type WorkOrderExecutor func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error)

type WorkOrderRunner struct {
	store             *WorkOrderStore
	hub               *orchestrator.Hub
	llmClient         *llm.Client
	heartbeatInterval time.Duration
	executor          WorkOrderExecutor
	onEvent           func(WorkOrderEvent)
	cancelMu          sync.Mutex
	cancels           map[int]context.CancelFunc
}

type WorkOrderRunnerOption func(*WorkOrderRunner)

func NewWorkOrderRunner(store *WorkOrderStore, hub *orchestrator.Hub, llmClient *llm.Client, opts ...WorkOrderRunnerOption) *WorkOrderRunner {
	r := &WorkOrderRunner{
		store:             store,
		hub:               hub,
		llmClient:         llmClient,
		heartbeatInterval: DefaultWorkOrderHeartbeatInterval,
		cancels:           make(map[int]context.CancelFunc),
	}
	r.executor = r.executeWorkOrder
	for _, opt := range opts {
		opt(r)
	}
	return r
}

func WithWorkOrderHeartbeatInterval(interval time.Duration) WorkOrderRunnerOption {
	return func(r *WorkOrderRunner) {
		if interval > 0 {
			r.heartbeatInterval = interval
		}
	}
}

func WithWorkOrderExecutor(executor WorkOrderExecutor) WorkOrderRunnerOption {
	return func(r *WorkOrderRunner) {
		if executor != nil {
			r.executor = executor
		}
	}
}

func WithWorkOrderEvents(onEvent func(WorkOrderEvent)) WorkOrderRunnerOption {
	return func(r *WorkOrderRunner) {
		r.onEvent = onEvent
	}
}

func (r *WorkOrderRunner) Start(taskID int) {
	go func() {
		_ = r.Run(context.Background(), taskID)
	}()
}

func (r *WorkOrderRunner) Run(ctx context.Context, taskID int) error {
	if r == nil || r.store == nil {
		return fmt.Errorf("work order runner is not configured")
	}
	task, ok := r.store.ClaimForRun(taskID, time.Now())
	if !ok {
		return nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	r.registerCancel(taskID, cancel)
	defer func() {
		r.unregisterCancel(taskID)
		cancel()
	}()

	stopHeartbeat := r.startHeartbeat(runCtx, taskID)
	defer stopHeartbeat()

	result, err := r.executor(runCtx, task)
	if _, ok := r.store.Get(taskID); !ok {
		return fmt.Errorf("work order #%d disappeared during execution", taskID)
	}
	if err != nil {
		if isWorkOrderCancellation(runCtx, err) {
			canceled := r.markInterrupted(taskID, err)
			r.emit(WorkOrderEvent{TaskID: taskID, Status: canceled.Status, Summary: canceled.Summary, Err: err})
			return err
		}
		r.store.Update(taskID, func(task *WorkOrder) {
			task.FinishedAt = time.Now()
			task.LastHeartbeat = time.Now()
			task.Status = "failed"
			task.Err = err.Error()
			task.Summary = "Execution failed. The work order needs inspection before continuing."
		})
		r.emit(WorkOrderEvent{TaskID: taskID, Status: "failed", Err: err})
		return err
	}
	if runCtx.Err() != nil {
		canceled := r.markInterrupted(taskID, runCtx.Err())
		r.emit(WorkOrderEvent{TaskID: taskID, Status: canceled.Status, Summary: canceled.Summary, Err: runCtx.Err()})
		return runCtx.Err()
	}
	completedTask, _ := r.store.Update(taskID, func(task *WorkOrder) {
		task.FinishedAt = time.Now()
		task.LastHeartbeat = time.Now()
		task.Status = "completed"
		task.Result = result
		if result != nil {
			task.RunID = result.RunID
			task.Artifacts = result.Artifacts
			task.ArtifactRefs = result.ArtifactRefs
			task.SessionID = result.SessionID
			task.BaselineCheckpointID = result.BaselineCheckpointID
			task.NodeRuns = result.NodeRuns
			task.NodeCheckpoints = result.NodeCheckpoints
			task.NodeSessions = result.NodeSessions
			task.NodeBackends = result.NodeBackends
			task.NodeArtifacts = result.NodeArtifacts
			task.NodeArtifactRefs = result.NodeArtifactRefs
			task.NodeMemoryProposals = result.NodeMemoryProposals
			task.MemoryReviews = result.MemoryReviews
			ApplyTokenPolicyReplacementSuggestions(task, time.Now())
		}
		task.Summary = SummarizeRunResult(result)
	})
	r.emit(WorkOrderEvent{TaskID: taskID, Status: "completed", Summary: completedTask.Summary})
	return nil
}

func (r *WorkOrderRunner) startHeartbeat(ctx context.Context, taskID int) func() {
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(r.heartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				r.store.Update(taskID, func(task *WorkOrder) {
					if task.Status == "running" {
						task.LastHeartbeat = time.Now()
					}
				})
			case <-ctx.Done():
				return
			case <-done:
				return
			}
		}
	}()
	return func() { close(done) }
}

func (r *WorkOrderRunner) executeWorkOrder(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
	if r.hub == nil {
		return nil, fmt.Errorf("hub is not configured")
	}
	runOpts := runOptionsForWorkOrder(task)
	if strings.HasPrefix(task.Route, "pipeline:") {
		pipelineName := strings.TrimPrefix(task.Route, "pipeline:")
		pipelinePath := filepath.Join("pipelines", pipelineName+".yaml")
		data, err := os.ReadFile(pipelinePath)
		if err != nil {
			return nil, fmt.Errorf("pipeline %s not found: %w", pipelineName, err)
		}
		var p pipeline.Pipeline
		if err := yaml.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		coord := coordinator.New(r.llmClient)
		pipeResult, err := pipeline.NewEngine(r.hub, r.llmClient, coord).RunWithOptions(ctx, &p, task.Goal, runOpts)
		if err != nil {
			return nil, err
		}
		return &orchestrator.RunResult{
			RunID:               pipeResult.RunID,
			Goal:                pipeResult.Goal,
			NodeOutput:          pipeResult.NodeOutput,
			NodeRuns:            pipeResult.NodeRuns,
			NodeCheckpoints:     pipeResult.NodeCheckpoints,
			NodeSessions:        pipeResult.NodeSessions,
			NodeBackends:        pipeResult.NodeBackends,
			NodeArtifacts:       pipeResult.NodeArtifacts,
			NodeArtifactRefs:    pipeResult.NodeArtifactRefs,
			NodeMemoryProposals: pipeResult.NodeMemoryProposals,
			MemoryReviews:       pipeResult.MemoryReviews,
			Artifacts:           pipeResult.Artifacts,
			ArtifactRefs:        pipeResult.ArtifactRefs,
			FinalOutput:         pipeResult.FinalOutput,
			Errors:              pipeResult.Errors,
		}, nil
	}
	if strings.HasPrefix(task.Route, "dag:") {
		dagName := strings.TrimPrefix(task.Route, "dag:")
		dagPath := ResolveDAGPath(dagName)
		if dagPath == "" {
			return r.hub.RunWithOptions(ctx, task.Goal, runOpts)
		}
		data, err := os.ReadFile(dagPath)
		if err != nil {
			return r.hub.RunWithOptions(ctx, task.Goal, runOpts)
		}
		var dag types.DAG
		if err := yaml.Unmarshal(data, &dag); err != nil {
			return r.hub.RunWithOptions(ctx, task.Goal, runOpts)
		}
		return r.hub.RunDAGWithOptions(ctx, &dag, runOpts)
	}
	return r.hub.RunWithOptions(ctx, task.Goal, runOpts)
}

func runOptionsForWorkOrder(task *WorkOrder) orchestrator.RunOptions {
	if task == nil || strings.TrimSpace(task.Workspace) == "" {
		return orchestrator.RunOptions{}
	}
	return orchestrator.RunOptions{HostWorkspaceRoot: task.Workspace}
}

func ResolveDAGPath(name string) string {
	paths := map[string]string{
		"three-way-research": filepath.Join("pipelines", "dags", "three-way-research.yaml"),
		"software-watch":     filepath.Join("pipelines", "software-watch-feature.yaml"),
		"research":           filepath.Join("dag", "research.yaml"),
	}
	return paths[name]
}

func SummarizeRunResult(result *orchestrator.RunResult) string {
	if result == nil {
		return "Finished without a recorded result."
	}
	if len(result.Errors) > 0 {
		return fmt.Sprintf("Completed with %d recorded errors across %d nodes.", len(result.Errors), len(result.NodeOutput))
	}
	if len(result.NodeOutput) == 0 {
		return "Completed, but no node outputs were recorded."
	}
	if len(result.Artifacts) > 0 {
		return fmt.Sprintf("Completed successfully with %d DAG nodes, final output size %d chars, and %d artifacts.", len(result.NodeOutput), len(result.FinalOutput), len(result.Artifacts))
	}
	return fmt.Sprintf("Completed successfully with %d DAG nodes and final output size %d chars.", len(result.NodeOutput), len(result.FinalOutput))
}

func (r *WorkOrderRunner) emit(event WorkOrderEvent) {
	if r.onEvent != nil {
		r.onEvent(event)
	}
}
