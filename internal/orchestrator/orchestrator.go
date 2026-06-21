// Package orchestrator defines the central hub that coordinates agents.
// Inspired by CloudWeGo: service governance + DAG orchestration.
package orchestrator

import (
	"context"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// Worker is the execution interface 鈥?the "hands".
// Implementations: GoroutineWorker (local), SandboxWorker (CubeSandbox via E2B).
type Worker interface {
	// Execute runs a single task and returns the result.
	Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error)
	// Name returns a human-readable identifier for logging/routing.
	Name() string
}

// BackendCapableWorker is an optional worker-fleet seam. Workers that implement
// it can declare which execution backends they satisfy, letting the scheduler
// route sandbox/goroutine/remote nodes intentionally instead of relying on
// registration order.
type BackendCapableWorker interface {
	SupportsBackend(backend types.BackendType) bool
}

// Coordinator is the planning interface 鈥?the "brain".
// It decomposes a high-level goal into a DAG of tasks.
type Coordinator interface {
	// Decompose breaks a user goal into a DAG of sub-tasks.
	Decompose(ctx context.Context, goal string) (*types.DAG, error)
	// Roster returns the available agent specs this coordinator can dispatch to.
	Roster() []types.AgentSpec
}

type MemoryProposalReviewer interface {
	ReviewMemoryProposals(ctx context.Context, mm *session.MemoryManager, storeName string, proposals []session.MemoryProposalRecord) ([]types.MemoryReviewResult, error)
}

// Orchestrator is the central hub that ties everything together.
type Orchestrator interface {
	// RegisterWorker adds a worker to the pool.
	RegisterWorker(w Worker)
	// RegisterCoordinator sets the planning brain.
	RegisterCoordinator(c Coordinator)
	// Run accepts a user goal, decomposes it, and executes the resulting DAG.
	Run(ctx context.Context, goal string) (*RunResult, error)
	// RunDAG executes a pre-defined DAG directly.
	RunDAG(ctx context.Context, dag *types.DAG) (*RunResult, error)
}

// RunResult captures the outcome of an orchestration run.
type RunResult struct {
	RunID                string                                  `json:"run_id,omitempty"`
	Goal                 string                                  `json:"goal"`
	DAG                  *types.DAG                              `json:"dag"`
	NodeOutput           map[string]string                       `json:"node_output"` // nodeID -> output
	NodeRuns             map[string]NodeRunRecord                `json:"node_runs,omitempty"`
	NodeCheckpoints      map[string]string                       `json:"node_checkpoints,omitempty"`
	NodeSessions         map[string]string                       `json:"node_sessions,omitempty"`
	NodeBackends         map[string]types.BackendType            `json:"node_backends,omitempty"`
	NodeArtifacts        map[string]map[string]string            `json:"node_artifacts,omitempty"`
	NodeArtifactRefs     map[string]map[string]types.ArtifactRef `json:"node_artifact_refs,omitempty"`
	NodeMemoryProposals  map[string][]types.MemoryProposal       `json:"node_memory_proposals,omitempty"`
	MemoryReviews        []types.MemoryReviewResult              `json:"memory_reviews,omitempty"`
	Artifacts            map[string]string                       `json:"artifacts,omitempty"`
	ArtifactRefs         map[string]types.ArtifactRef            `json:"artifact_refs,omitempty"`
	FinalOutput          string                                  `json:"final_output"`
	Errors               []string                                `json:"errors,omitempty"`
	SessionID            string                                  `json:"session_id"`   // master session for this run
	SessionTree          string                                  `json:"session_tree"` // ASCII tree of all sessions
	BaselineCheckpointID string                                  `json:"baseline_checkpoint_id,omitempty"`
}

// NodeRunRecord is the coordinator-owned execution ledger for a DAG node.
//
// It stores launch/result metadata needed for recovery, observability, and
// audit without embedding prompt text, tool transcripts, or memory contents.
type NodeRunRecord struct {
	RunID                string                    `json:"run_id,omitempty"`
	NodeID               string                    `json:"node_id"`
	TaskID               string                    `json:"task_id,omitempty"`
	AgentRole            string                    `json:"agent_role,omitempty"`
	MaxRetries           int                       `json:"max_retries,omitempty"`
	Attempts             int                       `json:"attempts,omitempty"`
	WorkerName           string                    `json:"worker_name,omitempty"`
	Status               string                    `json:"status"`
	Backend              types.BackendType         `json:"backend,omitempty"`
	RequireSandbox       bool                      `json:"require_sandbox,omitempty"`
	SandboxTemplate      string                    `json:"sandbox_template,omitempty"`
	InputSessionID       string                    `json:"input_session_id,omitempty"`
	InputCheckpointID    string                    `json:"input_checkpoint_id,omitempty"`
	OutputSessionID      string                    `json:"output_session_id,omitempty"`
	OutputCheckpointID   string                    `json:"output_checkpoint_id,omitempty"`
	WorkspaceSnapshotRef string                    `json:"workspace_snapshot_ref,omitempty"`
	WorkspaceDir         string                    `json:"workspace_dir,omitempty"`
	ArtifactDir          string                    `json:"artifact_dir,omitempty"`
	ArtifactNamespace    string                    `json:"artifact_namespace,omitempty"`
	MemoryProposalPolicy string                    `json:"memory_proposal_policy,omitempty"`
	Recovered            bool                      `json:"recovered,omitempty"`
	RecoverySource       string                    `json:"recovery_source,omitempty"`
	RecoveryCheckpointID string                    `json:"recovery_checkpoint_id,omitempty"`
	Degraded             bool                      `json:"degraded,omitempty"`
	FallbackReason       string                    `json:"fallback_reason,omitempty"`
	Success              bool                      `json:"success"`
	Error                string                    `json:"error,omitempty"`
	Model                string                    `json:"model,omitempty"`
	Tokens               int                       `json:"tokens,omitempty"`
	ArtifactCount        int                       `json:"artifact_count,omitempty"`
	MemoryProposalCount  int                       `json:"memory_proposal_count,omitempty"`
	Worktree             types.WorktreeReport      `json:"worktree,omitempty"`
	TokenPolicy          types.TokenPolicyDecision `json:"token_policy,omitempty"`
	StartedAt            time.Time                 `json:"started_at,omitempty"`
	FinishedAt           time.Time                 `json:"finished_at,omitempty"`
	Duration             time.Duration             `json:"duration,omitempty"`
}
