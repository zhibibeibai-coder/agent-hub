// Package types defines core data structures for the agent orchestration hub.
// Inspired by CloudWeGo: Agent == Service, Task == Request, Endpoint == Agent call.
package types

import (
	"context"
	"time"
)

// 鈹€鈹€鈹€ Agent Roster 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// AgentSpec defines a registered agent in the coordinator's roster.
type AgentSpec struct {
	Name         string             `yaml:"name" json:"name"`
	Role         string             `yaml:"role" json:"role"`
	SystemPrompt string             `yaml:"system_prompt" json:"system_prompt"`
	Tools        []string           `yaml:"tools" json:"tools"`
	Skills       []SkillBinding     `yaml:"skills,omitempty" json:"skills,omitempty"`
	MCPServers   []MCPServerBinding `yaml:"mcp_servers,omitempty" json:"mcp_servers,omitempty"`
	Model        string             `yaml:"model" json:"model"` // empty = default model route
	MaxRetries   int                `yaml:"max_retries" json:"max_retries"`
}

// SkillBinding is a role-scoped skill mount request passed through the launch contract.
type SkillBinding struct {
	Name     string         `yaml:"name" json:"name"`
	Config   map[string]any `yaml:"config,omitempty" json:"config,omitempty"`
	Enabled  bool           `yaml:"enabled" json:"enabled"`
	Required bool           `yaml:"required,omitempty" json:"required,omitempty"`
}

// MCPServerBinding is a role-scoped MCP server reference. Lifecycle is handled by the worker runtime.
type MCPServerBinding struct {
	Name      string            `yaml:"name" json:"name"`
	Transport string            `yaml:"transport,omitempty" json:"transport,omitempty"`
	Command   string            `yaml:"command,omitempty" json:"command,omitempty"`
	Args      []string          `yaml:"args,omitempty" json:"args,omitempty"`
	URL       string            `yaml:"url,omitempty" json:"url,omitempty"`
	Env       map[string]string `yaml:"env,omitempty" json:"env,omitempty"`
	Enabled   bool              `yaml:"enabled" json:"enabled"`
	Required  bool              `yaml:"required,omitempty" json:"required,omitempty"`
}

// 鈹€鈹€鈹€ Task & DAG 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// Task is a unit of work dispatched to a Worker.
type Task struct {
	ID      string         `json:"id"`
	Goal    string         `json:"goal"`
	Input   string         `json:"input"`
	Context map[string]any `json:"context,omitempty"`
	Agent   AgentSpec      `json:"agent"`
}

type BackendType string

const (
	BackendSandbox   BackendType = "sandbox"
	BackendGoroutine BackendType = "goroutine"
)

type OutputContract struct {
	ExpectStructuredArtifact bool `json:"expect_structured_artifact,omitempty"`
	AllowMemoryProposal      bool `json:"allow_memory_proposal,omitempty"`
}

type WorktreePolicy struct {
	Enabled              bool     `yaml:"enabled,omitempty" json:"enabled,omitempty"`
	RepoDir              string   `yaml:"repo_dir,omitempty" json:"repo_dir,omitempty"`
	BaseRef              string   `yaml:"base_ref,omitempty" json:"base_ref,omitempty"`
	Branch               string   `yaml:"branch,omitempty" json:"branch,omitempty"`
	WorktreeDir          string   `yaml:"worktree_dir,omitempty" json:"worktree_dir,omitempty"`
	VerificationCommands []string `yaml:"verification_commands,omitempty" json:"verification_commands,omitempty"`
	AutoMerge            bool     `yaml:"auto_merge,omitempty" json:"auto_merge,omitempty"`
	Cleanup              bool     `yaml:"cleanup,omitempty" json:"cleanup,omitempty"`
}

type WorktreeCommandReport struct {
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
}

type WorktreeReport struct {
	Enabled              bool                    `json:"enabled,omitempty"`
	Status               string                  `json:"status,omitempty"`
	RepoDir              string                  `json:"repo_dir,omitempty"`
	WorktreeDir          string                  `json:"worktree_dir,omitempty"`
	Branch               string                  `json:"branch,omitempty"`
	BaseRef              string                  `json:"base_ref,omitempty"`
	VerificationCommands []string                `json:"verification_commands,omitempty"`
	Verification         []WorktreeCommandReport `json:"verification,omitempty"`
	Commit               string                  `json:"commit,omitempty"`
	Merged               bool                    `json:"merged,omitempty"`
	Error                string                  `json:"error,omitempty"`
}

type MemoryProposal struct {
	SourceNode       string `json:"source_node"`
	SourceCheckpoint string `json:"source_checkpoint"`
	Kind             string `json:"kind"`
	ContentSummary   string `json:"content_summary"`
	WhyReusable      string `json:"why_reusable"`
}

type MemoryReviewResult struct {
	ProposalID string `json:"proposal_id"`
	Approved   bool   `json:"approved"`
	Reason     string `json:"reason"`
	MemoryID   string `json:"memory_id,omitempty"`
	MemoryPath string `json:"memory_path,omitempty"`
}

type ExecutionSpec struct {
	TaskID               string              `json:"task_id"`
	NodeID               string              `json:"node_id"`
	Goal                 string              `json:"goal"`
	Input                string              `json:"input"`
	Task                 Task                `json:"task"`
	Agent                AgentSpec           `json:"agent"`
	InputCheckpointID    string              `json:"input_checkpoint_id"`
	InputSessionID       string              `json:"input_session_id"`
	WorkspaceSnapshotRef string              `json:"workspace_snapshot_ref"`
	WorkspaceDir         string              `json:"workspace_dir"`
	MemoryIDs            []string            `json:"memory_ids,omitempty"`
	MergedContext        map[string]any      `json:"merged_context,omitempty"`
	ModelOverride        string              `json:"model_override,omitempty"`
	SandboxTemplate      string              `json:"sandbox_template,omitempty"`
	RequireSandbox       bool                `json:"require_sandbox,omitempty"`
	ArtifactDir          string              `json:"artifact_dir,omitempty"`
	ArtifactNamespace    string              `json:"artifact_namespace,omitempty"`
	MemoryProposalPolicy string              `json:"memory_proposal_policy,omitempty"`
	Skills               []SkillBinding      `json:"skills,omitempty"`
	MCPServers           []MCPServerBinding  `json:"mcp_servers,omitempty"`
	Capabilities         map[string]any      `json:"capabilities,omitempty"`
	AllowedToolNames     []string            `json:"allowed_tool_names,omitempty"`
	TimeoutSeconds       int                 `json:"timeout_seconds,omitempty"`
	OutputContract       OutputContract      `json:"output_contract,omitempty"`
	Worktree             WorktreePolicy      `yaml:"worktree,omitempty" json:"worktree,omitempty"`
	TokenPolicy          TokenPolicyDecision `json:"token_policy,omitempty"`
	Backend              BackendType         `json:"backend"`
}

// ArtifactRef is a backend-neutral pointer to a produced file.
//
// LocalPath is kept for Phase 2 backcompat with existing filesystem outputs;
// Backend and Ref are the seam future cloud/session-store adapters replace.
type ArtifactRef struct {
	Name         string    `json:"name"`
	Namespace    string    `json:"namespace,omitempty"`
	RelativePath string    `json:"relative_path,omitempty"`
	Backend      string    `json:"backend"`
	Ref          string    `json:"ref"`
	LocalPath    string    `json:"local_path,omitempty"`
	SizeBytes    int64     `json:"size_bytes,omitempty"`
	SHA256       string    `json:"sha256,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
}

// Result is the output of a Task execution.
type Result struct {
	TaskID               string                 `json:"task_id"`
	Output               string                 `json:"output"`
	Error                string                 `json:"error,omitempty"` // string for JSON serialization
	Duration             time.Duration          `json:"duration"`
	Model                string                 `json:"model"`
	Tokens               int                    `json:"tokens"`
	SessionID            string                 `json:"session_id,omitempty"`
	CheckpointID         string                 `json:"checkpoint_id,omitempty"`
	WorkspaceSnapshotRef string                 `json:"workspace_snapshot_ref,omitempty"`
	Artifacts            map[string]string      `json:"artifacts,omitempty"`
	ArtifactRefs         map[string]ArtifactRef `json:"artifact_refs,omitempty"`
	Backend              BackendType            `json:"backend,omitempty"`
	Degraded             bool                   `json:"degraded,omitempty"`
	FallbackReason       string                 `json:"fallback_reason,omitempty"`
	MemoryProposals      []MemoryProposal       `json:"memory_proposals,omitempty"`
	Worktree             WorktreeReport         `json:"worktree,omitempty"`
	TokenPolicy          TokenPolicyDecision    `json:"token_policy,omitempty"`
}

// Node in the DAG. Each node wraps a Task.
type Node struct {
	ID        string         `yaml:"id" json:"id"`
	Task      Task           `yaml:"task" json:"task"`
	DependsOn []string       `yaml:"depends_on" json:"depends_on"`
	Worktree  WorktreePolicy `yaml:"worktree,omitempty" json:"worktree,omitempty"`
}

// Edge defines a dependency between two nodes.
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// DAG is a complete workflow graph.
type DAG struct {
	Name  string  `yaml:"name" json:"name"`
	Nodes []*Node `yaml:"nodes" json:"nodes"`
	Edges []*Edge `yaml:"edges" json:"edges"`
}

// 鈹€鈹€鈹€ Middleware (CloudWeGo Onion Model) 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// WorkerEndpoint is the callable unit wrapped by middleware.
// Maps to Kitex: type Endpoint func(ctx, req, resp) error
type WorkerEndpoint func(ctx context.Context, spec ExecutionSpec) (Result, error)

// WorkerMiddleware wraps an endpoint 鈥?the onion layer.
// Maps to Kitex: type Middleware func(Endpoint) Endpoint
type WorkerMiddleware func(WorkerEndpoint) WorkerEndpoint

// 鈹€鈹€鈹€ Circuit Breaker 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// CBState models CLOSED / OPEN / HALF_OPEN.
type CBState int

const (
	CBClosed CBState = iota
	CBOpen
	CBHalfOpen
)

func (s CBState) String() string {
	switch s {
	case CBClosed:
		return "CLOSED"
	case CBOpen:
		return "OPEN"
	case CBHalfOpen:
		return "HALF_OPEN"
	default:
		return "UNKNOWN"
	}
}

// 鈹€鈹€鈹€ Session 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// SessionState captures agent state for fork/rollback/clone.
type SessionState struct {
	ID        string         `json:"id"`
	AgentName string         `json:"agent_name"`
	Context   map[string]any `json:"context"`
	History   []Message      `json:"history"`
	CreatedAt time.Time      `json:"created_at"`
	ParentID  string         `json:"parent_id,omitempty"`
}

// Message is a single turn in agent conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	ToolID  string `json:"tool_id,omitempty"`
}

// 鈹€鈹€鈹€ LLM 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// LLMRequest is the normalized request across backends.
type LLMRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// LLMResponse is the normalized response across backends.
type LLMResponse struct {
	Content    string `json:"content"`
	Model      string `json:"model"`
	TokensUsed int    `json:"tokens_used"`
}
