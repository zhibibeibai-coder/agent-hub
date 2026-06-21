package orchestrator

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type TargetNodeRequest struct {
	RunID                 string
	Goal                  string
	Node                  *types.Node
	BaselineCheckpointID  string
	DependencyCheckpoints map[string]string
	RunWorkspaceRoot      string
	HostWorkspaceRoot     string
}

func (e *DAGEngine) ExecuteTargetNode(ctx context.Context, req TargetNodeRequest, middleware ...types.WorkerMiddleware) (*RunResult, error) {
	if req.Node == nil {
		return nil, fmt.Errorf("target node is required")
	}
	runCtx := &phase1RunContext{
		runID:                valueOrDefault(req.RunID, "target-"+req.Node.ID),
		baselineCheckpointID: req.BaselineCheckpointID,
		runWorkspaceRoot:     valueOrDefault(req.RunWorkspaceRoot, filepath.Join(".", ".agent-hub-target-runs", req.Node.ID)),
		hostWorkspaceRoot:    req.HostWorkspaceRoot,
	}
	result := newTargetNodeRunResult(req, runCtx.runID)
	for depID, checkpointID := range req.DependencyCheckpoints {
		result.NodeCheckpoints[depID] = checkpointID
	}

	spec, sessionID, err := e.buildExecutionSpec(req.Node, runCtx, result)
	if err != nil {
		record := nodeBuildFailureRunRecord(req.Node, err)
		record.RunID = runCtx.runID
		result.NodeRuns[req.Node.ID] = record
		result.Errors = append(result.Errors, fmt.Sprintf("node %s: build execution spec: %v", req.Node.ID, err))
		e.recordNodeRun(ctx, record)
		return result, nil
	}

	worker := e.pickWorker(spec)
	if worker == nil {
		record := nodeNoWorkerRunRecord(req.Node, spec)
		record.RunID = runCtx.runID
		result.NodeRuns[req.Node.ID] = record
		result.Errors = append(result.Errors, fmt.Sprintf("node %s: no worker available", req.Node.ID))
		e.recordNodeRun(ctx, record)
		return result, nil
	}

	start := time.Now()
	runRecord := nodeLaunchRunRecord(req.Node, spec, worker.Name(), start)
	runRecord.RunID = runCtx.runID
	e.recordNodeRun(ctx, runRecord)

	attempts := &nodeAttemptCounter{}
	endpoint := e.buildMiddlewareChain(spec, middleware, attempts)
	res, err := executeNodeWithRetries(ctx, spec, endpoint, localNodeRetryBudget(spec, middleware))
	elapsed := time.Since(start)
	recovery := nodeRecoveryInfo{}
	if err != nil {
		if recoveredRes, recovered, ok := e.tryRecover(ctx, req.Node, &spec, endpoint); ok {
			res = recoveredRes
			recovery = recovered
			elapsed = time.Since(start)
		} else {
			e.recordNodeFailure(req.Node, sessionID, spec, &res, elapsed)
			mergeTargetNodeResult(result, req.Node.ID, &res)
			runRecord.Attempts = attempts.Count()
			finalRecord := finishNodeRunRecord(runRecord, &res, err, elapsed, recovery, false)
			result.NodeRuns[req.Node.ID] = finalRecord
			result.Errors = append(result.Errors, fmt.Sprintf("node %s [%s]: %v (took %v)", req.Node.ID, worker.Name(), err, elapsed))
			e.recordNodeRun(ctx, finalRecord)
			return result, nil
		}
	}

	e.recordNodeExecution(req.Node, sessionID, spec, &res, elapsed)
	mergeTargetNodeResult(result, req.Node.ID, &res)
	runRecord.Attempts = attempts.Count()
	finalRecord := finishNodeRunRecord(runRecord, &res, nil, elapsed, recovery, true)
	result.NodeRuns[req.Node.ID] = finalRecord
	e.recordNodeRun(ctx, finalRecord)
	return result, nil
}

func newTargetNodeRunResult(req TargetNodeRequest, runID string) *RunResult {
	return &RunResult{
		RunID:                runID,
		Goal:                 valueOrDefault(req.Goal, req.Node.Task.Goal),
		DAG:                  &types.DAG{Name: "targeted-node:" + req.Node.ID, Nodes: []*types.Node{req.Node}},
		NodeOutput:           make(map[string]string),
		NodeRuns:             make(map[string]NodeRunRecord),
		NodeCheckpoints:      make(map[string]string),
		NodeSessions:         make(map[string]string),
		NodeBackends:         make(map[string]types.BackendType),
		NodeArtifacts:        make(map[string]map[string]string),
		NodeArtifactRefs:     make(map[string]map[string]types.ArtifactRef),
		NodeMemoryProposals:  make(map[string][]types.MemoryProposal),
		Artifacts:            make(map[string]string),
		ArtifactRefs:         make(map[string]types.ArtifactRef),
		Errors:               make([]string, 0),
		BaselineCheckpointID: req.BaselineCheckpointID,
	}
}

func mergeTargetNodeResult(result *RunResult, nodeID string, res *types.Result) {
	result.NodeOutput[nodeID] = res.Output
	result.NodeCheckpoints[nodeID] = res.CheckpointID
	result.NodeSessions[nodeID] = res.SessionID
	result.NodeBackends[nodeID] = res.Backend
	recordRunArtifacts(result, nodeID, res)
	if len(res.MemoryProposals) > 0 {
		result.NodeMemoryProposals[nodeID] = append([]types.MemoryProposal(nil), res.MemoryProposals...)
	}
	result.FinalOutput = res.Output
}

func valueOrDefault(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}
