package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerLaunchRequest struct {
	ID                   string                   `json:"id"`
	Reason               string                   `json:"reason"`
	TaskID               string                   `json:"task_id,omitempty"`
	NodeID               string                   `json:"node_id,omitempty"`
	Backend              types.BackendType        `json:"backend,omitempty"`
	AgentRole            string                   `json:"agent_role,omitempty"`
	ModelOverride        string                   `json:"model_override,omitempty"`
	SessionID            string                   `json:"session_id,omitempty"`
	InputCheckpointID    string                   `json:"input_checkpoint_id,omitempty"`
	WorkspaceSnapshotRef string                   `json:"workspace_snapshot_ref,omitempty"`
	WorkspaceDir         string                   `json:"workspace_dir,omitempty"`
	SandboxTemplate      string                   `json:"sandbox_template,omitempty"`
	RequireSandbox       bool                     `json:"require_sandbox,omitempty"`
	Skills               []types.SkillBinding     `json:"skills,omitempty"`
	MCPServers           []types.MCPServerBinding `json:"mcp_servers,omitempty"`
	CreatedAt            time.Time                `json:"created_at"`
}

type WorkerLaunchRequestStore interface {
	Append(context.Context, WorkerLaunchRequest) error
}

type JSONLWorkerLaunchRequestStore struct {
	path string
	mu   sync.Mutex
}

func NewJSONLWorkerLaunchRequestStore(path string) *JSONLWorkerLaunchRequestStore {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	return &JSONLWorkerLaunchRequestStore{path: path}
}

func (s *JSONLWorkerLaunchRequestStore) Append(ctx context.Context, req WorkerLaunchRequest) error {
	if s == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := json.Marshal(redactWorkerLaunchRequestForPersistence(req))
	if err != nil {
		return err
	}
	if _, err := file.Write(append(data, '\n')); err != nil {
		return err
	}
	return nil
}

const launchRequestRedactedValue = "redacted"

func redactWorkerLaunchRequestForPersistence(req WorkerLaunchRequest) WorkerLaunchRequest {
	req.Skills = cloneSkillBindings(req.Skills)
	req.MCPServers = redactMCPServerBindingsForLaunchRequest(req.MCPServers)
	return req
}

func redactMCPServerBindingsForLaunchRequest(src []types.MCPServerBinding) []types.MCPServerBinding {
	if len(src) == 0 {
		return nil
	}
	dst := make([]types.MCPServerBinding, 0, len(src))
	for _, binding := range src {
		copied := types.MCPServerBinding{
			Name:      binding.Name,
			Transport: binding.Transport,
			Enabled:   binding.Enabled,
			Required:  binding.Required,
		}
		if binding.Command != "" {
			copied.Command = launchRequestRedactedValue
		}
		if binding.URL != "" {
			copied.URL = launchRequestRedactedValue
		}
		if len(binding.Args) > 0 {
			copied.Args = make([]string, len(binding.Args))
			for i := range copied.Args {
				copied.Args[i] = launchRequestRedactedValue
			}
		}
		if len(binding.Env) > 0 {
			copied.Env = make(map[string]string, len(binding.Env))
			for key := range binding.Env {
				copied.Env[key] = launchRequestRedactedValue
			}
		}
		dst = append(dst, copied)
	}
	return dst
}

func (p *Pool) recordLaunchRequest(ctx context.Context, spec types.ExecutionSpec, reason string) string {
	if p == nil || p.launchRequests == nil {
		return ""
	}
	req := WorkerLaunchRequest{
		ID:                   p.nextLaunchRequestID(spec),
		Reason:               reason,
		TaskID:               spec.TaskID,
		NodeID:               spec.NodeID,
		Backend:              spec.Backend,
		AgentRole:            spec.Agent.Role,
		ModelOverride:        spec.ModelOverride,
		SessionID:            spec.InputSessionID,
		InputCheckpointID:    spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		WorkspaceDir:         spec.WorkspaceDir,
		SandboxTemplate:      spec.SandboxTemplate,
		RequireSandbox:       spec.RequireSandbox,
		Skills:               cloneSkillBindings(spec.Skills),
		MCPServers:           cloneMCPServerBindings(spec.MCPServers),
		CreatedAt:            time.Now().UTC(),
	}
	if err := p.launchRequests.Append(ctx, req); err != nil {
		return ""
	}
	return req.ID
}

func (p *Pool) nextLaunchRequestID(spec types.ExecutionSpec) string {
	seq := p.launchRequestSeq.Add(1)
	return fmt.Sprintf("%s-%s-%d-%d", launchRequestIDPart(spec.TaskID), launchRequestIDPart(spec.NodeID), time.Now().UnixNano(), seq)
}

func launchRequestIDPart(value string) string {
	return safeWorkerNamePart(value)
}
