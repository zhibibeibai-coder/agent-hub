package worker

import (
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/artifact"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// LaunchContract is the backend-agnostic execution contract bound per DAG node.
// It keeps backend choice, workspace/session inputs, and mounted capabilities
// explicit so goroutine and sandbox workers can consume the same runtime shape.
type LaunchContract struct {
	Backend              types.BackendType
	WorkspaceDir         string
	WorkspaceSnapshotRef string
	SandboxTemplate      string
	RequireSandbox       bool
	SessionID            string
	InputCheckpointID    string
	ModelOverride        string
	ArtifactDir          string
	ArtifactNamespace    string
	ArtifactStore        artifact.StoreBackend
	MemoryProposalPolicy string
	Worktree             types.WorktreePolicy
	Skills               []types.SkillBinding
	MCPServers           []types.MCPServerBinding
	MCPManager           MCPManager
	MCPContexts          []harness.MCPContext
	AllowedToolNames     []string
	AllowedTools         []tools.Tool
	Capabilities         harness.Capabilities
	Timeout              time.Duration
}
