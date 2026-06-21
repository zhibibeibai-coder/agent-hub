package receptionist

import (
	"sort"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkOrderLaunchStatus struct {
	RequestID         string            `json:"request_id"`
	State             string            `json:"state"`
	WorkerName        string            `json:"worker_name,omitempty"`
	Backend           types.BackendType `json:"backend,omitempty"`
	AgentRole         string            `json:"agent_role,omitempty"`
	Harness           string            `json:"harness,omitempty"`
	CapabilityProfile string            `json:"capability_profile,omitempty"`
	ModelOverride     string            `json:"model_override,omitempty"`
	SessionID         string            `json:"session_id,omitempty"`
	InputCheckpointID string            `json:"input_checkpoint_id,omitempty"`
	SandboxTemplate   string            `json:"sandbox_template,omitempty"`
	SkillCount        int               `json:"skill_count,omitempty"`
	MCPServerCount    int               `json:"mcp_server_count,omitempty"`
	Attempts          int               `json:"attempts,omitempty"`
	LastError         string            `json:"last_error,omitempty"`
	CreatedAt         time.Time         `json:"created_at,omitempty"`
	UpdatedAt         time.Time         `json:"updated_at,omitempty"`
	LaunchedAt        *time.Time        `json:"launched_at,omitempty"`
	AdmittedAt        *time.Time        `json:"admitted_at,omitempty"`
	RetiringAt        *time.Time        `json:"retiring_at,omitempty"`
	RetiredAt         *time.Time        `json:"retired_at,omitempty"`
}

func cloneWorkerLaunchStatuses(src []WorkOrderLaunchStatus) []WorkOrderLaunchStatus {
	if len(src) == 0 {
		return nil
	}
	dst := make([]WorkOrderLaunchStatus, len(src))
	for i, entry := range src {
		dst[i] = entry
		dst[i].LaunchedAt = cloneTimePtr(entry.LaunchedAt)
		dst[i].AdmittedAt = cloneTimePtr(entry.AdmittedAt)
		dst[i].RetiringAt = cloneTimePtr(entry.RetiringAt)
		dst[i].RetiredAt = cloneTimePtr(entry.RetiredAt)
	}
	sort.SliceStable(dst, func(i, j int) bool {
		if dst[i].UpdatedAt.Equal(dst[j].UpdatedAt) {
			return dst[i].RequestID < dst[j].RequestID
		}
		return dst[i].UpdatedAt.Before(dst[j].UpdatedAt)
	})
	return dst
}

func cloneTimePtr(src *time.Time) *time.Time {
	if src == nil {
		return nil
	}
	clone := *src
	return &clone
}
