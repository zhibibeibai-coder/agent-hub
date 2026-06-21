package orchestrator

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/artifact"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// DAGEngine is the core execution engine that runs a DAG.
type DAGEngine struct {
	workers        map[string]Worker
	sessions       *session.Store
	memMgr         *session.MemoryManager
	workspaceStore session.WorkspaceSnapshotBackend
	nodeRunLedger  NodeRunLedger
	tokenPolicy    TokenPolicyDecider
	defaultBackend types.BackendType
	requireSandbox bool
	mu             sync.RWMutex
}

type dagNodeState string

const (
	dagNodePending   dagNodeState = "pending"
	dagNodeRunning   dagNodeState = "running"
	dagNodeSucceeded dagNodeState = "succeeded"
	dagNodeFailed    dagNodeState = "failed"
	dagNodeBlocked   dagNodeState = "blocked"
)

func NewDAGEngine() *DAGEngine {
	return &DAGEngine{
		workers:        make(map[string]Worker),
		workspaceStore: session.NewFileWorkspaceSnapshotBackend(""),
		tokenPolicy:    NewDefaultTokenPolicy(),
		defaultBackend: types.BackendSandbox,
	}
}

func (e *DAGEngine) SetSessionStore(ss *session.Store) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sessions = ss
}

func (e *DAGEngine) SetMemoryManager(mm *session.MemoryManager) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.memMgr = mm
}

func (e *DAGEngine) SetWorkspaceSnapshotBackend(backend session.WorkspaceSnapshotBackend) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if backend == nil {
		backend = session.NewFileWorkspaceSnapshotBackend("")
	}
	e.workspaceStore = backend
}

func (e *DAGEngine) SetNodeRunLedger(ledger NodeRunLedger) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.nodeRunLedger = ledger
}

func (e *DAGEngine) SetTokenPolicy(policy TokenPolicyDecider) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.tokenPolicy = policy
}

func (e *DAGEngine) SetDefaultBackend(backend types.BackendType) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.defaultBackend = backend
}

func (e *DAGEngine) SetRequireSandbox(require bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.requireSandbox = require
}

func (e *DAGEngine) RegisterWorker(w Worker) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.workers[w.Name()] = w
}

func (e *DAGEngine) RegisterWorkers(ws []Worker) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, w := range ws {
		e.workers[w.Name()] = w
	}
}

func (e *DAGEngine) GetWorker(name string) Worker {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.workers[name]
}

func (e *DAGEngine) WorkerCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.workers)
}

func (e *DAGEngine) ExecuteDAG(ctx context.Context, dag *types.DAG, runCtx *phase1RunContext, middleware ...types.WorkerMiddleware) (*RunResult, error) {
	if dag == nil {
		return nil, fmt.Errorf("DAG is required")
	}
	if len(dag.Nodes) == 0 {
		return nil, fmt.Errorf("DAG has no nodes")
	}
	if runCtx == nil {
		return nil, fmt.Errorf("phase1 run context is required")
	}
	if err := validateDAG(dag); err != nil {
		return nil, err
	}

	result := &RunResult{
		RunID:               runCtx.runID,
		Goal:                dag.Name,
		DAG:                 dag,
		NodeOutput:          make(map[string]string),
		NodeRuns:            make(map[string]NodeRunRecord),
		NodeCheckpoints:     make(map[string]string),
		NodeSessions:        make(map[string]string),
		NodeBackends:        make(map[string]types.BackendType),
		NodeArtifacts:       make(map[string]map[string]string),
		NodeArtifactRefs:    make(map[string]map[string]types.ArtifactRef),
		NodeMemoryProposals: make(map[string][]types.MemoryProposal),
		Artifacts:           make(map[string]string),
		ArtifactRefs:        make(map[string]types.ArtifactRef),
		Errors:              make([]string, 0),
	}

	dependedBy := make(map[string][]string)
	for _, node := range dag.Nodes {
		for _, dep := range node.DependsOn {
			dependedBy[dep] = append(dependedBy[dep], node.ID)
		}
	}

	state := make(map[string]dagNodeState)
	pendingCount := make(map[string]int)
	for _, node := range dag.Nodes {
		state[node.ID] = dagNodePending
		pendingCount[node.ID] = len(node.DependsOn)
	}

	var resultMu sync.Mutex
	var wg sync.WaitGroup

	isReady := func(nodeID string) bool {
		return state[nodeID] == dagNodePending && pendingCount[nodeID] == 0
	}
	var markDependentsBlockedLocked func(failedID string)
	markDependentsBlockedLocked = func(failedID string) {
		for _, dependentID := range dependedBy[failedID] {
			if isTerminalNodeState(state[dependentID]) {
				continue
			}
			state[dependentID] = dagNodeBlocked
			result.Errors = append(result.Errors,
				fmt.Sprintf("node %s: blocked by failed dependency %s", dependentID, failedID))
			markDependentsBlockedLocked(dependentID)
		}
	}

	executeNode := func(node *types.Node) {
		defer wg.Done()

		spec, sessionID, err := e.buildExecutionSpec(node, runCtx, result)
		if err != nil {
			record := nodeBuildFailureRunRecord(node, err)
			record.RunID = runCtx.runID
			resultMu.Lock()
			result.Errors = append(result.Errors, fmt.Sprintf("node %s: build execution spec: %v", node.ID, err))
			result.NodeRuns[node.ID] = record
			state[node.ID] = dagNodeFailed
			markDependentsBlockedLocked(node.ID)
			resultMu.Unlock()
			e.recordNodeRun(ctx, record)
			return
		}

		attempts := &nodeAttemptCounter{}
		endpoint := e.buildMiddlewareChain(spec, middleware, attempts)
		worker := e.pickWorker(spec)
		if worker == nil {
			record := nodeNoWorkerRunRecord(node, spec)
			record.RunID = runCtx.runID
			resultMu.Lock()
			result.Errors = append(result.Errors, fmt.Sprintf("node %s: no worker available", node.ID))
			result.NodeRuns[node.ID] = record
			state[node.ID] = dagNodeFailed
			markDependentsBlockedLocked(node.ID)
			resultMu.Unlock()
			e.recordNodeRun(ctx, record)
			return
		}

		start := time.Now()
		runRecord := nodeLaunchRunRecord(node, spec, worker.Name(), start)
		runRecord.RunID = runCtx.runID
		e.recordNodeRun(ctx, runRecord)
		res, err := executeNodeWithRetries(ctx, spec, endpoint, localNodeRetryBudget(spec, middleware))
		elapsed := time.Since(start)
		recovery := nodeRecoveryInfo{}

		resultMu.Lock()
		defer resultMu.Unlock()

		if err != nil {
			if recoveredRes, recovered, ok := e.tryRecover(ctx, node, &spec, endpoint); ok {
				res = recoveredRes
				recovery = recovered
				elapsed = time.Since(start)
			} else {
				e.recordNodeFailure(node, sessionID, spec, &res, elapsed)
				result.NodeCheckpoints[node.ID] = res.CheckpointID
				result.NodeSessions[node.ID] = res.SessionID
				result.NodeBackends[node.ID] = res.Backend
				if res.Output != "" {
					result.NodeOutput[node.ID] = res.Output
				}
				recordRunArtifacts(result, node.ID, &res)
				if len(res.MemoryProposals) > 0 {
					result.NodeMemoryProposals[node.ID] = append([]types.MemoryProposal(nil), res.MemoryProposals...)
				}
				runRecord.Attempts = attempts.Count()
				finalRecord := finishNodeRunRecord(runRecord, &res, err, elapsed, recovery, false)
				result.NodeRuns[node.ID] = finalRecord
				e.recordNodeRun(ctx, finalRecord)
				result.Errors = append(result.Errors,
					fmt.Sprintf("node %s [%s]: %v (took %v)", node.ID, worker.Name(), err, elapsed))
				state[node.ID] = dagNodeFailed
				markDependentsBlockedLocked(node.ID)
				return
			}
		}

		e.recordNodeExecution(node, sessionID, spec, &res, elapsed)

		result.NodeOutput[node.ID] = res.Output
		result.NodeCheckpoints[node.ID] = res.CheckpointID
		result.NodeSessions[node.ID] = res.SessionID
		result.NodeBackends[node.ID] = res.Backend
		recordRunArtifacts(result, node.ID, &res)
		if len(res.MemoryProposals) > 0 {
			result.NodeMemoryProposals[node.ID] = append([]types.MemoryProposal(nil), res.MemoryProposals...)
		}
		runRecord.Attempts = attempts.Count()
		finalRecord := finishNodeRunRecord(runRecord, &res, nil, elapsed, recovery, true)
		result.NodeRuns[node.ID] = finalRecord
		e.recordNodeRun(ctx, finalRecord)
		state[node.ID] = dagNodeSucceeded

		fmt.Printf("[%s] %s completed in %v (model: %s, tokens: %d, backend: %s, checkpoint: %s)\n",
			node.ID, worker.Name(), elapsed, res.Model, res.Tokens, res.Backend, res.CheckpointID)

		for _, dependentID := range dependedBy[node.ID] {
			pendingCount[dependentID]--
		}
	}

	for {
		resultMu.Lock()
		var ready []*types.Node
		for _, node := range dag.Nodes {
			if isReady(node.ID) {
				ready = append(ready, node)
				state[node.ID] = dagNodeRunning
			}
		}
		allDone := allNodeStatesTerminal(state)
		resultMu.Unlock()

		if len(ready) == 0 {
			if allDone {
				break
			}
			wg.Wait()
			resultMu.Lock()
			unresolved := make([]string, 0)
			for _, node := range dag.Nodes {
				if !isTerminalNodeState(state[node.ID]) {
					unresolved = append(unresolved, node.ID)
					state[node.ID] = dagNodeBlocked
				}
			}
			if len(unresolved) > 0 {
				result.Errors = append(result.Errors, fmt.Sprintf("DAG stalled with unresolved node(s): %s", strings.Join(unresolved, ", ")))
			}
			resultMu.Unlock()
			break
		}

		for _, node := range ready {
			wg.Add(1)
			go executeNode(node)
		}
		wg.Wait()
	}

	if output, ok := result.NodeOutput["synthesize"]; ok {
		result.FinalOutput = output
	} else {
		for _, node := range dag.Nodes {
			if out, ok := result.NodeOutput[node.ID]; ok {
				result.FinalOutput = out
			}
		}
	}
	return result, nil
}

func (e *DAGEngine) buildExecutionSpec(node *types.Node, runCtx *phase1RunContext, result *RunResult) (types.ExecutionSpec, string, error) {
	sessionID := e.sessions.NewSession(node.Task.Agent.Role, node.Task.Goal)
	tokenDecision := e.decideTokenPolicy(node, node.Task.Agent.Model)

	parentCheckpointIDs := make([]string, 0, len(node.DependsOn))
	if len(node.DependsOn) == 0 {
		parentCheckpointIDs = append(parentCheckpointIDs, e.policyInputCheckpointID(node, runCtx, tokenDecision))
	} else {
		for _, depID := range node.DependsOn {
			ckptID := result.NodeCheckpoints[depID]
			if ckptID == "" {
				return types.ExecutionSpec{}, "", fmt.Errorf("missing upstream checkpoint for dependency %s", depID)
			}
			parentCheckpointIDs = append(parentCheckpointIDs, ckptID)
		}
	}

	mergedCtx, mergedInput, memoryIDs, workspaceSnapshotRef, err := e.mergeInputCheckpoints(node, parentCheckpointIDs, runCtx)
	if err != nil {
		return types.ExecutionSpec{}, "", err
	}

	workspaceDir := filepath.Join(runCtx.runWorkspaceRoot, "nodes", node.ID)
	if err := e.restoreWorkspace(workspaceSnapshotRef, workspaceDir); err != nil {
		return types.ExecutionSpec{}, "", fmt.Errorf("restore workspace for %s: %w", node.ID, err)
	}
	artifactDir := filepath.Join(workspaceDir, "artifacts")

	backend := e.defaultExecutionBackend()
	worktreePolicy := node.Worktree
	if worktreePolicy.Enabled && strings.TrimSpace(worktreePolicy.RepoDir) == "" {
		worktreePolicy.RepoDir = runCtx.hostWorkspaceRoot
	}
	modelOverride := node.Task.Agent.Model
	if tokenDecision.ModelOverride != "" {
		modelOverride = tokenDecision.ModelOverride
	}
	spec := types.ExecutionSpec{
		TaskID:               node.Task.ID,
		NodeID:               node.ID,
		Goal:                 node.Task.Goal,
		Input:                mergedInput,
		Task:                 node.Task,
		Agent:                node.Task.Agent,
		InputCheckpointID:    strings.Join(parentCheckpointIDs, ","),
		InputSessionID:       sessionID,
		WorkspaceSnapshotRef: workspaceSnapshotRef,
		WorkspaceDir:         workspaceDir,
		MemoryIDs:            memoryIDs,
		MergedContext:        mergedCtx,
		ModelOverride:        modelOverride,
		SandboxTemplate:      "default",
		RequireSandbox:       e.sandboxRequired(),
		ArtifactDir:          artifactDir,
		ArtifactNamespace:    node.ID,
		MemoryProposalPolicy: "proposal_only",
		Skills:               cloneSkillBindings(node.Task.Agent.Skills),
		MCPServers:           cloneMCPServerBindings(node.Task.Agent.MCPServers),
		AllowedToolNames:     node.Task.Agent.Tools,
		TimeoutSeconds:       600,
		OutputContract:       types.OutputContract{},
		Worktree:             worktreePolicy,
		TokenPolicy:          tokenDecision,
		Backend:              backend,
	}
	spec.Task.Context = mergedCtx
	return spec, sessionID, nil
}

func (e *DAGEngine) mergeInputCheckpoints(node *types.Node, checkpointIDs []string, runCtx *phase1RunContext) (map[string]any, string, []string, string, error) {
	merged := map[string]any{}
	memorySet := make(map[string]bool)
	var inputBuilder strings.Builder
	var workspaceRef string

	for idx, checkpointID := range checkpointIDs {
		cp := e.sessions.GetCheckpoint(checkpointID)
		if cp == nil {
			return nil, "", nil, "", fmt.Errorf("checkpoint %s not found", checkpointID)
		}
		ns := fmt.Sprintf("upstream.%s", checkpointID)
		merged[ns] = cp.Context
		for _, memoryID := range cp.MemoryIDs {
			memorySet[memoryID] = true
		}
		if err := e.hydrateApprovedMemory(checkpointID, cp, merged, &inputBuilder); err != nil {
			return nil, "", nil, "", err
		}
		if idx == 0 {
			workspaceRef = cp.WorkspaceSnapshotRef
		}
		if len(cp.TaskResults) > 0 {
			for nodeID, output := range cp.TaskResults {
				key := fmt.Sprintf("upstream.%s.task_result.%s", checkpointID, nodeID)
				if _, exists := merged[key]; exists {
					return nil, "", nil, "", fmt.Errorf("merge conflict on %s", key)
				}
				merged[key] = output
			}
		}
		for _, h := range cp.History {
			inputBuilder.WriteString(fmt.Sprintf("\n[%s][%s]\n%s\n", h.SourceNode, h.SourceCheckpoint, h.Content))
		}
	}

	if node.Task.Input != "" {
		inputBuilder.WriteString("\n")
		inputBuilder.WriteString(node.Task.Input)
	}
	if workspaceRef == "" {
		workspaceRef = runCtx.baselineCheckpointID
	}

	var memoryIDs []string
	for id := range memorySet {
		memoryIDs = append(memoryIDs, id)
	}
	sort.Strings(memoryIDs)
	return merged, strings.TrimSpace(inputBuilder.String()), memoryIDs, workspaceRef, nil
}

func (e *DAGEngine) hydrateApprovedMemory(checkpointID string, cp *session.Checkpoint, merged map[string]any, inputBuilder *strings.Builder) error {
	if cp == nil || e.memMgr == nil {
		return nil
	}
	for _, proposal := range cp.MemoryProposals {
		if !proposal.Approved || proposal.MemoryID == "" || proposal.MemoryPath == "" {
			continue
		}
		store := e.memMgr.GetStore(proposal.MemoryID)
		if store == nil {
			return fmt.Errorf("approved memory store %s not found for checkpoint %s", proposal.MemoryID, checkpointID)
		}
		mem, ok := store.Get(proposal.MemoryPath)
		if !ok {
			return fmt.Errorf("approved memory %s/%s not found for checkpoint %s", proposal.MemoryID, proposal.MemoryPath, checkpointID)
		}

		key := fmt.Sprintf("upstream.%s.memory.%s.%s",
			checkpointID,
			safeContextSegment(proposal.MemoryID),
			safeContextSegment(proposal.MemoryPath),
		)
		if _, exists := merged[key]; exists {
			return fmt.Errorf("merge conflict on %s", key)
		}
		content := truncateMemoryContent(mem.Content)
		merged[key] = map[string]string{
			"memory_id": proposal.MemoryID,
			"path":      proposal.MemoryPath,
			"sha256":    mem.SHA256,
			"content":   content,
		}
		inputBuilder.WriteString(fmt.Sprintf("\n[approved-memory][%s][%s:%s]\n%s\n",
			checkpointID, proposal.MemoryID, proposal.MemoryPath, content))
	}
	return nil
}

func (e *DAGEngine) recordNodeExecution(node *types.Node, sessionID string, spec types.ExecutionSpec, res *types.Result, elapsed time.Duration) {
	e.recordNodeResult(node, sessionID, spec, res, elapsed, true)
}

func enforceRequiredSandboxResult(spec types.ExecutionSpec, res *types.Result) error {
	if !spec.RequireSandbox {
		return nil
	}
	if res == nil {
		return fmt.Errorf("required sandbox result rejected: missing worker result")
	}
	var problems []string
	if res.Backend != types.BackendSandbox {
		problems = append(problems, fmt.Sprintf("backend %q is not sandbox", res.Backend))
	}
	if res.Degraded {
		reason := strings.TrimSpace(res.FallbackReason)
		if reason == "" {
			reason = "degraded result"
		}
		problems = append(problems, reason)
	}
	if len(problems) == 0 {
		return nil
	}
	msg := "required sandbox result rejected: " + strings.Join(problems, "; ")
	res.Degraded = true
	if strings.TrimSpace(res.Error) == "" {
		res.Error = msg
	}
	if strings.TrimSpace(res.FallbackReason) == "" {
		res.FallbackReason = msg
	} else if !strings.Contains(res.FallbackReason, msg) {
		res.FallbackReason += "; " + msg
	}
	return fmt.Errorf("%s", msg)
}

func (e *DAGEngine) recordNodeFailure(node *types.Node, sessionID string, spec types.ExecutionSpec, res *types.Result, elapsed time.Duration) {
	if res == nil {
		res = &types.Result{}
	}
	if res.Backend == "" {
		res.Backend = spec.Backend
	}
	res.Degraded = true
	if strings.TrimSpace(res.FallbackReason) == "" {
		res.FallbackReason = strings.TrimSpace(res.Error)
	}
	e.recordNodeResult(node, sessionID, spec, res, elapsed, false)
}

func (e *DAGEngine) recordNodeResult(node *types.Node, sessionID string, spec types.ExecutionSpec, res *types.Result, elapsed time.Duration, success bool) {
	if res.TokenPolicy.IsZero() {
		res.TokenPolicy = spec.TokenPolicy
	}
	res.Artifacts, res.ArtifactRefs = artifact.NormalizeLegacyAndRefs(res.Artifacts, res.ArtifactRefs, spec.ArtifactNamespace)

	workspaceSnapshotRef := res.WorkspaceSnapshotRef
	snapshotFailed := false
	if workspaceSnapshotRef == "" || workspaceSnapshotRef == spec.WorkspaceSnapshotRef {
		if snapshotRef, err := e.captureWorkspaceSnapshot(spec.WorkspaceDir, node.ID); err == nil {
			workspaceSnapshotRef = snapshotRef
		} else {
			log.Printf("[dag] WARNING: workspace snapshot failed for node %s: %v 鈥?checkpoint marked degraded", node.ID, err)
			snapshotFailed = true
		}
	}

	// If snapshot failed, mark checkpoint as degraded so it won't be used for recovery
	degraded := res.Degraded || snapshotFailed
	fallbackReason := res.FallbackReason
	if snapshotFailed && fallbackReason == "" {
		fallbackReason = "workspace snapshot failed"
	}
	if !success && fallbackReason == "" && res.Error != "" {
		fallbackReason = res.Error
	}
	output := res.Output
	if output == "" && res.Error != "" {
		output = "[error] " + res.Error
	}

	parentCheckpointIDs := splitCheckpointIDs(spec.InputCheckpointID)
	historyWithSource := []session.CheckpointMessage{
		{Role: "user", Content: spec.Input, SourceNode: node.ID, SourceCheckpoint: spec.InputCheckpointID},
		{Role: "assistant", Content: output, SourceNode: node.ID, SourceCheckpoint: spec.InputCheckpointID},
	}
	cp := &session.Checkpoint{
		SessionID:            sessionID,
		ParentCheckpointIDs:  parentCheckpointIDs,
		WorkspaceSnapshotRef: workspaceSnapshotRef,
		MemoryIDs:            append([]string(nil), spec.MemoryIDs...),
		Artifacts:            cloneStringMap(res.Artifacts),
		ArtifactRefs:         artifact.CloneRefs(res.ArtifactRefs),
		TaskResults:          map[string]string{node.ID: output},
		Context:              cloneMap(spec.MergedContext),
		History:              historyWithSource,
		Goal:                 spec.Goal,
		AgentName:            spec.Agent.Role,
		Backend:              session.BackendType(res.Backend),
		Degraded:             degraded,
		FallbackReason:       fallbackReason,
		SourceNodes:          []string{node.ID},
		ModelUsed:            res.Model,
		TokensUsed:           res.Tokens,
		DurationMillis:       elapsed.Milliseconds(),
		Success:              success,
		MemoryProposals:      proposalRecords(node.ID, res.MemoryProposals),
	}
	ckptID, ckptErr := e.sessions.NewCheckpoint(sessionID, cp)
	if ckptErr == nil {
		for i := range cp.MemoryProposals {
			cp.MemoryProposals[i].ID = fmt.Sprintf("memprop-%s-%s-%d", ckptID, node.ID, i+1)
			if cp.MemoryProposals[i].SourceCheckpoint == "" {
				cp.MemoryProposals[i].SourceCheckpoint = ckptID
			}
		}
		res.CheckpointID = ckptID
		res.WorkspaceSnapshotRef = workspaceSnapshotRef
		res.SessionID = sessionID
	}

	history := []types.Message{
		{Role: "user", Content: spec.Input},
		{Role: "assistant", Content: output},
	}
	e.sessions.Record(sessionID, history, map[string]string{node.ID: output}, session.SessionMetrics{
		Tokens: res.Tokens, Model: res.Model, Duration: elapsed, Success: success,
	})
	tag := "task-completed"
	if !success {
		tag = "task-failed"
	}
	if success && (strings.Contains(node.ID, "synthesize") || strings.Contains(node.ID, "final")) {
		tag = "smart"
	}
	e.sessions.Snapshot(sessionID, tag)
}

func (e *DAGEngine) restoreWorkspace(snapshotRef, workspaceDir string) error {
	if snapshotRef == "" {
		return nil
	}
	return e.workspaceSnapshotBackend().Restore(e.sessions, snapshotRef, workspaceDir)
}

func (e *DAGEngine) captureWorkspaceSnapshot(workspaceDir, nodeID string) (string, error) {
	if workspaceDir == "" {
		return "", nil
	}
	return e.captureWorkspaceSnapshotInRoot(
		workspaceDir,
		nodeID+"-"+time.Now().Format("150405"),
		filepath.Join(filepath.Dir(workspaceDir), "_snapshots"),
	)
}

func (e *DAGEngine) captureWorkspaceSnapshotInRoot(workspaceDir, name, rootDir string) (string, error) {
	if workspaceDir == "" {
		return "", nil
	}
	return e.workspaceSnapshotBackend().Capture(e.sessions, workspaceDir, session.WorkspaceSnapshotOptions{
		Name:    name,
		RootDir: rootDir,
	})
}

func (e *DAGEngine) workspaceSnapshotBackend() session.WorkspaceSnapshotBackend {
	e.mu.RLock()
	backend := e.workspaceStore
	e.mu.RUnlock()
	if backend == nil {
		return session.NewFileWorkspaceSnapshotBackend("")
	}
	return backend
}

func (e *DAGEngine) recordNodeRun(ctx context.Context, record NodeRunRecord) {
	e.mu.RLock()
	ledger := e.nodeRunLedger
	e.mu.RUnlock()
	if ledger == nil {
		return
	}
	if err := ledger.RecordNodeRun(ctx, record); err != nil {
		log.Printf("[dag] WARNING: node run ledger write failed for run %s node %s: %v", record.RunID, record.NodeID, err)
	}
}

func splitCheckpointIDs(joined string) []string {
	if strings.TrimSpace(joined) == "" {
		return nil
	}
	parts := strings.Split(joined, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func cloneMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func recordRunArtifacts(result *RunResult, nodeID string, res *types.Result) {
	if result == nil || res == nil {
		return
	}
	res.Artifacts, res.ArtifactRefs = artifact.NormalizeLegacyAndRefs(res.Artifacts, res.ArtifactRefs, nodeID)
	if len(res.Artifacts) > 0 {
		result.NodeArtifacts[nodeID] = cloneStringMap(res.Artifacts)
		for name, path := range res.Artifacts {
			result.Artifacts[nodeID+"/"+name] = path
		}
	}
	if len(res.ArtifactRefs) > 0 {
		result.NodeArtifactRefs[nodeID] = artifact.CloneRefs(res.ArtifactRefs)
		for name, ref := range res.ArtifactRefs {
			mergedKey := nodeID + "/" + name
			ref.Name = mergedKey
			if ref.Namespace == "" {
				ref.Namespace = nodeID
			}
			result.ArtifactRefs[mergedKey] = ref
		}
	}
}

func cloneSkillBindings(src []types.SkillBinding) []types.SkillBinding {
	if len(src) == 0 {
		return nil
	}
	dst := make([]types.SkillBinding, 0, len(src))
	for _, binding := range src {
		copied := binding
		if len(binding.Config) > 0 {
			copied.Config = cloneMap(binding.Config)
		}
		dst = append(dst, copied)
	}
	return dst
}

func cloneMCPServerBindings(src []types.MCPServerBinding) []types.MCPServerBinding {
	if len(src) == 0 {
		return nil
	}
	dst := make([]types.MCPServerBinding, 0, len(src))
	for _, binding := range src {
		copied := binding
		if len(binding.Args) > 0 {
			copied.Args = append([]string(nil), binding.Args...)
		}
		if len(binding.Env) > 0 {
			copied.Env = make(map[string]string, len(binding.Env))
			for key, value := range binding.Env {
				copied.Env[key] = value
			}
		}
		dst = append(dst, copied)
	}
	return dst
}

func safeContextSegment(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		case r == '.' || r == '/' || r == '\\' || r == ' ':
			b.WriteRune('_')
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "_-")
}

func truncateMemoryContent(content string) string {
	content = strings.TrimSpace(content)
	const limit = 4096
	if len(content) <= limit {
		return content
	}
	return content[:limit] + "\n...[truncated]"
}

func proposalRecords(nodeID string, proposals []types.MemoryProposal) []session.MemoryProposalRecord {
	if len(proposals) == 0 {
		return nil
	}
	records := make([]session.MemoryProposalRecord, 0, len(proposals))
	for _, proposal := range proposals {
		if proposal.SourceNode == "" {
			proposal.SourceNode = nodeID
		}
		records = append(records, session.MemoryProposalRecord{
			SourceNode:       proposal.SourceNode,
			SourceCheckpoint: proposal.SourceCheckpoint,
			Kind:             proposal.Kind,
			ContentSummary:   proposal.ContentSummary,
			WhyReusable:      proposal.WhyReusable,
		})
	}
	return records
}

func (e *DAGEngine) defaultExecutionBackend() types.BackendType {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.defaultBackend == "" {
		return types.BackendSandbox
	}
	return e.defaultBackend
}

func (e *DAGEngine) sandboxRequired() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.requireSandbox
}

func (e *DAGEngine) buildMiddlewareChain(spec types.ExecutionSpec, middleware []types.WorkerMiddleware, attempts *nodeAttemptCounter) types.WorkerEndpoint {
	base := func(ctx context.Context, s types.ExecutionSpec) (types.Result, error) {
		worker := e.pickWorker(s)
		if worker == nil {
			return types.Result{}, fmt.Errorf("no worker available")
		}
		attempts.Add()
		return worker.Execute(ctx, s)
	}
	wrapped := base
	for i := len(middleware) - 1; i >= 0; i-- {
		wrapped = middleware[i](wrapped)
	}
	return wrapped
}

func (e *DAGEngine) pickWorker(spec types.ExecutionSpec) Worker {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, w := range e.workers {
		if spec.Backend == "" {
			return w
		}
		capable, declaresBackend := w.(BackendCapableWorker)
		if !declaresBackend {
			continue
		}
		if capable.SupportsBackend(spec.Backend) {
			return w
		}
	}
	return nil
}

func isTerminalNodeState(state dagNodeState) bool {
	return state == dagNodeSucceeded || state == dagNodeFailed || state == dagNodeBlocked
}

func allNodeStatesTerminal(states map[string]dagNodeState) bool {
	for _, state := range states {
		if !isTerminalNodeState(state) {
			return false
		}
	}
	return true
}

func validateDAG(dag *types.DAG) error {
	if dag == nil {
		return fmt.Errorf("DAG is required")
	}
	if len(dag.Nodes) == 0 {
		return fmt.Errorf("DAG has no nodes")
	}
	nodesByID := make(map[string]*types.Node, len(dag.Nodes))
	for idx, node := range dag.Nodes {
		if node == nil {
			return fmt.Errorf("DAG node at index %d is nil", idx)
		}
		id := strings.TrimSpace(node.ID)
		if id == "" {
			return fmt.Errorf("DAG node at index %d has empty id", idx)
		}
		if _, exists := nodesByID[id]; exists {
			return fmt.Errorf("DAG has duplicate node id %q", id)
		}
		nodesByID[id] = node
	}
	for _, node := range dag.Nodes {
		for _, dep := range node.DependsOn {
			dep = strings.TrimSpace(dep)
			if dep == "" {
				return fmt.Errorf("node %s has empty dependency id", node.ID)
			}
			if _, exists := nodesByID[dep]; !exists {
				return fmt.Errorf("node %s depends on unknown node %s", node.ID, dep)
			}
		}
	}

	visiting := make(map[string]bool, len(nodesByID))
	visited := make(map[string]bool, len(nodesByID))
	var visit func(id string) error
	visit = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("DAG has a dependency cycle involving node %s", id)
		}
		if visited[id] {
			return nil
		}
		visiting[id] = true
		for _, dep := range nodesByID[id].DependsOn {
			if err := visit(strings.TrimSpace(dep)); err != nil {
				return err
			}
		}
		visiting[id] = false
		visited[id] = true
		return nil
	}
	for id := range nodesByID {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
