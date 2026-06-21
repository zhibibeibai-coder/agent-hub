package orchestrator

import (
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type nodeRecoveryInfo struct {
	Recovered    bool
	Source       string
	CheckpointID string
}

func nodeLaunchRunRecord(node *types.Node, spec types.ExecutionSpec, workerName string, startedAt time.Time) NodeRunRecord {
	record := NodeRunRecord{
		NodeID:               spec.NodeID,
		TaskID:               spec.TaskID,
		AgentRole:            spec.Agent.Role,
		MaxRetries:           spec.Agent.MaxRetries,
		WorkerName:           workerName,
		Status:               "running",
		Backend:              spec.Backend,
		RequireSandbox:       spec.RequireSandbox,
		SandboxTemplate:      spec.SandboxTemplate,
		InputSessionID:       spec.InputSessionID,
		InputCheckpointID:    spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		WorkspaceDir:         spec.WorkspaceDir,
		ArtifactDir:          spec.ArtifactDir,
		ArtifactNamespace:    spec.ArtifactNamespace,
		MemoryProposalPolicy: spec.MemoryProposalPolicy,
		TokenPolicy:          spec.TokenPolicy,
		StartedAt:            startedAt,
	}
	if record.NodeID == "" && node != nil {
		record.NodeID = node.ID
	}
	if record.TaskID == "" && node != nil {
		record.TaskID = node.Task.ID
	}
	if record.AgentRole == "" && node != nil {
		record.AgentRole = node.Task.Agent.Role
	}
	if record.MaxRetries == 0 && node != nil {
		record.MaxRetries = node.Task.Agent.MaxRetries
	}
	return record
}

func finishNodeRunRecord(record NodeRunRecord, res *types.Result, err error, elapsed time.Duration, recovery nodeRecoveryInfo, success bool) NodeRunRecord {
	record.Duration = elapsed
	if !record.StartedAt.IsZero() {
		record.FinishedAt = record.StartedAt.Add(elapsed)
	} else {
		record.FinishedAt = time.Now()
	}
	record.Success = success
	record.Status = "completed"
	if !success {
		record.Status = "failed"
	}
	record.Recovered = recovery.Recovered
	record.RecoverySource = recovery.Source
	record.RecoveryCheckpointID = recovery.CheckpointID
	if res != nil {
		if res.Backend != "" {
			record.Backend = res.Backend
		}
		record.OutputSessionID = res.SessionID
		record.OutputCheckpointID = res.CheckpointID
		if res.WorkspaceSnapshotRef != "" {
			record.WorkspaceSnapshotRef = res.WorkspaceSnapshotRef
		}
		record.Degraded = res.Degraded
		record.FallbackReason = res.FallbackReason
		record.Model = res.Model
		record.Tokens = res.Tokens
		record.ArtifactCount = len(res.ArtifactRefs)
		if record.ArtifactCount == 0 {
			record.ArtifactCount = len(res.Artifacts)
		}
		record.MemoryProposalCount = len(res.MemoryProposals)
		record.Worktree = res.Worktree
		if !res.TokenPolicy.IsZero() {
			record.TokenPolicy = res.TokenPolicy
		}
		if strings.TrimSpace(res.Error) != "" {
			record.Error = res.Error
		}
	}
	if err != nil {
		record.Error = err.Error()
	}
	return record
}

func nodeBuildFailureRunRecord(node *types.Node, err error) NodeRunRecord {
	now := time.Now()
	record := NodeRunRecord{
		Status:     "failed",
		Success:    false,
		StartedAt:  now,
		FinishedAt: now,
	}
	if node != nil {
		record.NodeID = node.ID
		record.TaskID = node.Task.ID
		record.AgentRole = node.Task.Agent.Role
		record.MaxRetries = node.Task.Agent.MaxRetries
	}
	if err != nil {
		record.Error = err.Error()
	}
	return record
}

func nodeNoWorkerRunRecord(node *types.Node, spec types.ExecutionSpec) NodeRunRecord {
	now := time.Now()
	record := nodeLaunchRunRecord(node, spec, "", now)
	record.Status = "failed"
	record.Success = false
	record.FinishedAt = now
	record.Duration = 0
	record.Error = "no worker available"
	return record
}
