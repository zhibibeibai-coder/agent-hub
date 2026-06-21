package worker

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

const WorkerProcessContractV1 = "agent-hub-worker-process-v1"

type WorkerProcessContract struct {
	Version      string                   `json:"version"`
	WorkerID     string                   `json:"worker_id"`
	Backend      types.BackendType        `json:"backend"`
	Heartbeat    WorkerHeartbeatSchema    `json:"heartbeat"`
	AcceptedTask WorkerAcceptedTaskSchema `json:"accepted_task"`
	Result       WorkerResultSchema       `json:"result"`
	Retirement   WorkerRetirementSchema   `json:"retirement"`
	Boundary     WorkerBoundarySchema     `json:"boundary"`
}

type WorkerHeartbeatSchema struct {
	IntervalSeconds int      `json:"interval_seconds"`
	TTLSeconds      int      `json:"ttl_seconds"`
	HealthStates    []string `json:"health_states"`
	ReadinessStates []string `json:"readiness_states"`
}

type WorkerAcceptedTaskSchema struct {
	RequireTaskID            bool                `json:"require_task_id"`
	RequireNodeID            bool                `json:"require_node_id"`
	RequireSessionID         bool                `json:"require_session_id"`
	RequireCheckpointID      bool                `json:"require_checkpoint_id"`
	RequireWorkspaceSnapshot bool                `json:"require_workspace_snapshot"`
	AllowedBackends          []types.BackendType `json:"allowed_backends"`
}

type WorkerResultSchema struct {
	RequireStatus      bool `json:"require_status"`
	RequireDuration    bool `json:"require_duration"`
	RequireArtifactRef bool `json:"require_artifact_ref"`
	RequireLogRef      bool `json:"require_log_ref"`
}

type WorkerRetirementSchema struct {
	SupportsDrain   bool     `json:"supports_drain"`
	SupportsCancel  bool     `json:"supports_cancel"`
	SupportsRelease bool     `json:"supports_release"`
	States          []string `json:"states"`
}

type WorkerBoundarySchema struct {
	SecretInjection  string `json:"secret_injection"`
	LogsRedacted     bool   `json:"logs_redacted"`
	ArtifactRefsOnly bool   `json:"artifact_refs_only"`
	NoRawEnvValues   bool   `json:"no_raw_env_values"`
}

func DefaultWorkerProcessContract(workerID string, backend types.BackendType) WorkerProcessContract {
	return WorkerProcessContract{
		Version:  WorkerProcessContractV1,
		WorkerID: strings.TrimSpace(workerID),
		Backend:  backend,
		Heartbeat: WorkerHeartbeatSchema{
			IntervalSeconds: 5,
			TTLSeconds:      30,
			HealthStates:    []string{"healthy", "unhealthy"},
			ReadinessStates: []string{"ready", "draining", "retired"},
		},
		AcceptedTask: WorkerAcceptedTaskSchema{
			RequireTaskID:            true,
			RequireNodeID:            true,
			RequireSessionID:         true,
			RequireCheckpointID:      true,
			RequireWorkspaceSnapshot: true,
			AllowedBackends:          []types.BackendType{backend},
		},
		Result: WorkerResultSchema{
			RequireStatus:      true,
			RequireDuration:    true,
			RequireArtifactRef: true,
			RequireLogRef:      true,
		},
		Retirement: WorkerRetirementSchema{
			SupportsDrain:   true,
			SupportsCancel:  true,
			SupportsRelease: true,
			States:          []string{"draining", "retired", "retire_failed"},
		},
		Boundary: WorkerBoundarySchema{
			SecretInjection:  "refs_only",
			LogsRedacted:     true,
			ArtifactRefsOnly: true,
			NoRawEnvValues:   true,
		},
	}
}

func ValidateWorkerProcessContract(contract WorkerProcessContract) error {
	if strings.TrimSpace(contract.Version) != WorkerProcessContractV1 {
		return fmt.Errorf("unsupported worker process contract version %q", contract.Version)
	}
	if strings.TrimSpace(contract.WorkerID) == "" {
		return fmt.Errorf("worker process contract requires worker_id")
	}
	if contract.Backend != types.BackendSandbox && contract.Backend != types.BackendGoroutine {
		return fmt.Errorf("worker process contract backend %q is not supported", contract.Backend)
	}
	if err := validateHeartbeatSchema(contract.Heartbeat); err != nil {
		return err
	}
	if err := validateAcceptedTaskSchema(contract.AcceptedTask, contract.Backend); err != nil {
		return err
	}
	if !contract.Result.RequireStatus || !contract.Result.RequireDuration ||
		!contract.Result.RequireArtifactRef || !contract.Result.RequireLogRef {
		return fmt.Errorf("worker result schema must require status, duration, artifact refs, and log refs")
	}
	if !contract.Retirement.SupportsDrain || !contract.Retirement.SupportsCancel || !contract.Retirement.SupportsRelease ||
		!hasString(contract.Retirement.States, "draining") || !hasString(contract.Retirement.States, "retired") {
		return fmt.Errorf("worker retirement schema must support drain, cancel, release, draining, and retired")
	}
	if contract.Boundary.SecretInjection != "refs_only" || !contract.Boundary.LogsRedacted ||
		!contract.Boundary.ArtifactRefsOnly || !contract.Boundary.NoRawEnvValues {
		return fmt.Errorf("worker boundary must use refs-only secrets, redacted logs, artifact refs, and no raw env values")
	}
	return nil
}

func validateHeartbeatSchema(schema WorkerHeartbeatSchema) error {
	if schema.IntervalSeconds <= 0 || schema.TTLSeconds <= schema.IntervalSeconds {
		return fmt.Errorf("worker heartbeat schema requires positive interval and ttl greater than interval")
	}
	if !hasString(schema.HealthStates, "healthy") || !hasString(schema.HealthStates, "unhealthy") {
		return fmt.Errorf("worker heartbeat schema requires healthy and unhealthy states")
	}
	if !hasString(schema.ReadinessStates, "ready") || !hasString(schema.ReadinessStates, "draining") {
		return fmt.Errorf("worker heartbeat schema requires ready and draining states")
	}
	return nil
}

func validateAcceptedTaskSchema(schema WorkerAcceptedTaskSchema, backend types.BackendType) error {
	if !schema.RequireTaskID || !schema.RequireNodeID || !schema.RequireSessionID ||
		!schema.RequireCheckpointID || !schema.RequireWorkspaceSnapshot {
		return fmt.Errorf("worker accepted task schema must require task, node, session, checkpoint, and workspace snapshot refs")
	}
	for _, allowed := range schema.AllowedBackends {
		if allowed == backend {
			return nil
		}
	}
	return fmt.Errorf("worker accepted task schema must include backend %q", backend)
}

func hasString(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), want) {
			return true
		}
	}
	return false
}
