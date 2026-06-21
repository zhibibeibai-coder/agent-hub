package harness

import (
	"context"

	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type Harness interface {
	Name() string
	Run(ctx context.Context, input Input, env Env) (Output, error)
}

type Input struct {
	Task         types.Task
	SystemPrompt string
}

type Output struct {
	Content    string
	Model      string
	TokensUsed int
}

type Env struct {
	Workspace     string
	Model         string
	Skills        []types.SkillBinding
	SkillContexts []SkillContext
	MCPServers    []types.MCPServerBinding
	MCPContexts   []MCPContext
	AllowedTools  []tools.Tool
	Session       *SessionCheckpoint
	Capabilities  Capabilities
	CommandRunner CommandRunner
}

// SkillContext is the execution-time, read-only materialization of a declared skill.
type SkillContext struct {
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Instructions string `json:"instructions,omitempty"`
	Source       string `json:"source,omitempty"`
	Available    bool   `json:"available"`
	Error        string `json:"error,omitempty"`
}

type SkillResolver interface {
	ResolveSkills(bindings []types.SkillBinding) []SkillContext
}

// MCPContext is the execution-time, redacted runtime state for a declared MCP server.
// It deliberately excludes command, args, and env so prompt context cannot leak secrets.
type MCPContext struct {
	Name      string   `json:"name"`
	Transport string   `json:"transport,omitempty"`
	Available bool     `json:"available"`
	Tools     []string `json:"tools,omitempty"`
	Error     string   `json:"error,omitempty"`
}

type SessionCheckpoint struct {
	SessionID   string `json:"session_id"`
	SnapshotID  string `json:"snapshot_id"`
	TokensPrior int    `json:"tokens_prior"`
}

type Capabilities struct {
	ReadFS          bool `json:"read_fs"`
	WriteFS         bool `json:"write_fs"`
	WriteSourceRepo bool `json:"write_source_repo"`
	ExecuteCommands bool `json:"execute_commands"`
	NetworkAccess   bool `json:"network_access"`
}

type CommandRunner interface {
	Run(ctx context.Context, command string, workDir string) (CommandResult, error)
}

type CommandResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
}
