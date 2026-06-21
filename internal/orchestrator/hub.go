package orchestrator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type Hub struct {
	coordinator    Coordinator
	engine         *DAGEngine
	middleware     []types.WorkerMiddleware
	sessions       *session.Store
	memoryManager  *session.MemoryManager
	memoryReviewer MemoryProposalReviewer
}

func NewHub(coordinator Coordinator, engine *DAGEngine) *Hub {
	ss := session.NewStore()
	if engine != nil {
		engine.SetSessionStore(ss)
	}
	return &Hub{coordinator: coordinator, engine: engine, sessions: ss}
}

func (h *Hub) SetSessionStore(ss *session.Store) {
	h.sessions = ss
	h.engine.SetSessionStore(ss)
}

func (h *Hub) SetMemoryManager(mm *session.MemoryManager) {
	h.memoryManager = mm
	h.engine.SetMemoryManager(mm)
}

func (h *Hub) SetMemoryReviewer(reviewer MemoryProposalReviewer) {
	h.memoryReviewer = reviewer
}

func (h *Hub) SetNodeRunLedger(ledger NodeRunLedger) {
	h.engine.SetNodeRunLedger(ledger)
}

func (h *Hub) SessionStore() *session.Store                { return h.sessions }
func (h *Hub) MemoryManager() *session.MemoryManager       { return h.memoryManager }
func (h *Hub) SetMiddleware(mws ...types.WorkerMiddleware) { h.middleware = mws }
func (h *Hub) RegisterWorker(w Worker)                     { h.engine.RegisterWorker(w) }
func (h *Hub) RegisterCoordinator(c Coordinator)           { h.coordinator = c }
func (h *Hub) Run(ctx context.Context, goal string) (*RunResult, error) {
	return h.executeWithSessions(ctx, goal, nil, RunOptions{})
}

func (h *Hub) RunWithOptions(ctx context.Context, goal string, opts RunOptions) (*RunResult, error) {
	return h.executeWithSessions(ctx, goal, nil, opts)
}
func (h *Hub) RunDAG(ctx context.Context, dag *types.DAG) (*RunResult, error) {
	return h.executeWithSessions(ctx, dag.Name, dag, RunOptions{})
}

func (h *Hub) RunDAGWithOptions(ctx context.Context, dag *types.DAG, opts RunOptions) (*RunResult, error) {
	return h.executeWithSessions(ctx, dag.Name, dag, opts)
}

func (h *Hub) RunTargetNode(ctx context.Context, req TargetNodeRequest) (*RunResult, error) {
	if h == nil || h.engine == nil {
		return nil, fmt.Errorf("hub engine is not configured")
	}
	if req.RunWorkspaceRoot == "" {
		req.RunWorkspaceRoot = filepath.Join(os.TempDir(), "agent-hub-target-runs", req.Node.ID+"-"+time.Now().Format("20060102-150405.000000000"))
	}
	if req.HostWorkspaceRoot == "" {
		if cwd, err := os.Getwd(); err == nil {
			req.HostWorkspaceRoot = cwd
		}
	}
	return h.engine.ExecuteTargetNode(ctx, req, h.middleware...)
}

func (h *Hub) executeWithSessions(ctx context.Context, goal string, preDefinedDAG *types.DAG, opts RunOptions) (*RunResult, error) {
	var dag *types.DAG
	var err error
	if preDefinedDAG != nil {
		dag = preDefinedDAG
	} else {
		dag, err = h.coordinator.Decompose(ctx, goal)
		if err != nil {
			return nil, fmt.Errorf("decompose: %w", err)
		}
	}

	fmt.Printf("\n=== DAG: %s ===\n", dag.Name)
	for _, node := range dag.Nodes {
		if len(node.DependsOn) > 0 {
			fmt.Printf("  [%s] depends on %v\n", node.ID, node.DependsOn)
		} else {
			fmt.Printf("  [%s] (no dependencies - parallel)\n", node.ID)
		}
	}
	fmt.Println()

	runCtx, err := h.initPhase1RunWithOptions(goal, opts)
	if err != nil {
		return nil, err
	}

	result, err := h.engine.ExecuteDAG(ctx, dag, runCtx, h.middleware...)
	if result == nil {
		return nil, err
	}
	result.SessionID = runCtx.runSessionID
	result.BaselineCheckpointID = runCtx.baselineCheckpointID
	result.MemoryReviews = h.reviewPendingMemoryProposals(ctx)

	result.SessionTree = h.sessions.TreeString()
	result.SessionID = runCtx.runSessionID
	fmt.Printf("\n=== Session Tree ===\n%s", result.SessionTree)
	return result, nil
}

func (h *Hub) reviewPendingMemoryProposals(ctx context.Context) []types.MemoryReviewResult {
	proposals := h.sessions.ListPendingMemoryProposals()
	if len(proposals) == 0 {
		return nil
	}
	if h.memoryReviewer == nil {
		results := make([]types.MemoryReviewResult, 0, len(proposals))
		for _, proposal := range proposals {
			results = append(results, types.MemoryReviewResult{
				ProposalID: proposal.ID,
				Approved:   false,
				Reason:     "coordinator memory reviewer unavailable",
			})
		}
		h.sessions.ApplyMemoryReviewResults(results)
		return results
	}
	results, err := h.memoryReviewer.ReviewMemoryProposals(ctx, h.memoryManager, "coordinator-approved", proposals)
	if err != nil {
		results = make([]types.MemoryReviewResult, 0, len(proposals))
		for _, proposal := range proposals {
			results = append(results, types.MemoryReviewResult{
				ProposalID: proposal.ID,
				Approved:   false,
				Reason:     "coordinator memory review failed: " + err.Error(),
			})
		}
	}
	h.sessions.ApplyMemoryReviewResults(results)
	return results
}

var _ Orchestrator = (*Hub)(nil)
