package receptionist

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func RenderWorkOrderAnswer(task *WorkOrder, kind DeskActionKind) string {
	if task == nil {
		return "Task not found.\n"
	}
	switch kind {
	case DeskActionExplainTask:
		return renderWorkOrderExplanation(task)
	case DeskActionShowArtifacts:
		return renderWorkOrderArtifacts(task)
	case DeskActionShowCheckpoints:
		return renderWorkOrderCheckpoints(task)
	case DeskActionShowFailures:
		return renderWorkOrderFailures(task)
	default:
		return renderWorkOrderExplanation(task)
	}
}

func renderWorkOrderExplanation(task *WorkOrder) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Task #%d status: %s\n", task.ID, task.Status))
	switch task.Status {
	case "waiting":
		if task.WaitingOn != "" {
			b.WriteString(fmt.Sprintf("It is waiting for approval: %s\n", task.WaitingOn))
		} else {
			b.WriteString("It is waiting for user input before the coordinator can continue.\n")
		}
	case "failed":
		if task.Err != "" {
			b.WriteString(fmt.Sprintf("It failed with error: %s\n", task.Err))
		} else {
			b.WriteString("It is marked failed, but no error string was recorded.\n")
		}
		appendResultErrors(&b, task)
	case "running":
		b.WriteString("It is currently running in the background.\n")
		if !task.LastHeartbeat.IsZero() {
			b.WriteString(fmt.Sprintf("Last heartbeat: %s\n", task.LastHeartbeat.Format(time.RFC3339)))
		}
	case "queued":
		b.WriteString("It is queued and ready for the work-order runner or daemon to claim.\n")
	case "completed":
		if task.Result != nil && len(task.Result.Errors) > 0 {
			b.WriteString("It completed with recorded errors that need inspection.\n")
			appendResultErrors(&b, task)
		} else {
			b.WriteString("It completed successfully.\n")
		}
		if task.Summary != "" {
			b.WriteString(fmt.Sprintf("Summary: %s\n", task.Summary))
		}
	case "rejected":
		b.WriteString("It was rejected by the user and will not run automatically.\n")
	default:
		if task.Summary != "" {
			b.WriteString(fmt.Sprintf("Summary: %s\n", task.Summary))
		}
	}
	if task.WaitingOn != "" && task.Status != "waiting" {
		b.WriteString(fmt.Sprintf("Waiting note: %s\n", task.WaitingOn))
	}
	return b.String()
}

func renderWorkOrderArtifacts(task *WorkOrder) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Artifacts for task #%d\n", task.ID))
	if len(task.Artifacts) == 0 && len(task.ArtifactRefs) == 0 && len(task.NodeArtifacts) == 0 && len(task.NodeArtifactRefs) == 0 {
		b.WriteString("No artifact refs are recorded yet.\n")
		return b.String()
	}
	if len(task.Artifacts) > 0 {
		b.WriteString("top_level:\n")
		for _, key := range sortedStringKeys(task.Artifacts) {
			b.WriteString(fmt.Sprintf("  %s: %s\n", key, filepath.Clean(task.Artifacts[key])))
		}
	}
	if len(task.NodeArtifacts) > 0 {
		b.WriteString("node_artifacts:\n")
		for _, nodeID := range sortedNestedStringKeys(task.NodeArtifacts) {
			b.WriteString(fmt.Sprintf("  %s:\n", nodeID))
			for _, key := range sortedStringKeys(task.NodeArtifacts[nodeID]) {
				b.WriteString(fmt.Sprintf("    %s: %s\n", key, filepath.Clean(task.NodeArtifacts[nodeID][key])))
			}
		}
	}
	if len(task.ArtifactRefs) > 0 {
		b.WriteString("structured_refs:\n")
		for _, key := range sortedArtifactRefKeys(task.ArtifactRefs) {
			b.WriteString(fmt.Sprintf("  %s: %s\n", key, renderArtifactRef(task.ArtifactRefs[key])))
		}
	}
	if len(task.NodeArtifactRefs) > 0 {
		b.WriteString("node_structured_refs:\n")
		for _, nodeID := range sortedNestedArtifactRefKeys(task.NodeArtifactRefs) {
			b.WriteString(fmt.Sprintf("  %s:\n", nodeID))
			for _, key := range sortedArtifactRefKeys(task.NodeArtifactRefs[nodeID]) {
				b.WriteString(fmt.Sprintf("    %s: %s\n", key, renderArtifactRef(task.NodeArtifactRefs[nodeID][key])))
			}
		}
	}
	return b.String()
}

func renderWorkOrderCheckpoints(task *WorkOrder) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Session lineage for task #%d\n", task.ID))
	if task.RunID != "" {
		b.WriteString(fmt.Sprintf("run_id: %s\n", task.RunID))
	}
	if task.SessionID != "" {
		b.WriteString(fmt.Sprintf("session_id: %s\n", task.SessionID))
	}
	if task.BaselineCheckpointID != "" {
		b.WriteString(fmt.Sprintf("baseline_checkpoint: %s\n", task.BaselineCheckpointID))
	}
	if len(task.NodeCheckpoints) == 0 && len(task.NodeSessions) == 0 && len(task.NodeBackends) == 0 && len(task.NodeRuns) == 0 {
		b.WriteString("No node checkpoint refs are recorded yet.\n")
	} else {
		for _, nodeID := range sortedNodeIDs(task) {
			parts := make([]string, 0, 3)
			if ckpt := task.NodeCheckpoints[nodeID]; ckpt != "" {
				parts = append(parts, "checkpoint="+ckpt)
			}
			if sessionID := task.NodeSessions[nodeID]; sessionID != "" {
				parts = append(parts, "session="+sessionID)
			}
			if backend := task.NodeBackends[nodeID]; backend != "" {
				parts = append(parts, "backend="+string(backend))
			}
			b.WriteString(fmt.Sprintf("%s: %s\n", nodeID, strings.Join(parts, " | ")))
		}
	}
	if len(task.NodeRuns) > 0 {
		b.WriteString("node_runs:\n")
		for _, nodeID := range sortedNodeRunIDs(task.NodeRuns) {
			b.WriteString(fmt.Sprintf("%s: %s\n", nodeID, renderNodeRun(task.NodeRuns[nodeID])))
		}
	}
	if len(task.NodeMemoryProposals) > 0 {
		b.WriteString("memory_proposals:\n")
		for _, nodeID := range sortedMemoryProposalNodeIDs(task.NodeMemoryProposals) {
			b.WriteString(fmt.Sprintf("%s: %d proposal(s)\n", nodeID, len(task.NodeMemoryProposals[nodeID])))
		}
	}
	if len(task.MemoryReviews) > 0 {
		b.WriteString("memory_reviews:\n")
		for _, review := range task.MemoryReviews {
			status := "rejected"
			if review.Approved {
				status = "approved"
			}
			ref := review.MemoryPath
			if ref == "" {
				ref = review.MemoryID
			}
			if ref == "" {
				ref = "-"
			}
			b.WriteString(fmt.Sprintf("%s: %s | ref=%s | reason=%s\n", review.ProposalID, status, ref, review.Reason))
		}
	}
	return b.String()
}

func renderWorkOrderFailures(task *WorkOrder) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Failure trace for task #%d\n", task.ID))
	if task.Status == "failed" && task.Err != "" {
		b.WriteString(fmt.Sprintf("task_error: %s\n", task.Err))
	}
	if task.WaitingOn != "" {
		b.WriteString(fmt.Sprintf("waiting_on: %s\n", task.WaitingOn))
	}
	if !appendResultErrors(&b, task) && task.Status != "failed" && task.WaitingOn == "" {
		b.WriteString("No failure or blocked branch is recorded for this work order.\n")
	}
	return b.String()
}

func appendResultErrors(b *strings.Builder, task *WorkOrder) bool {
	if task == nil || task.Result == nil || len(task.Result.Errors) == 0 {
		return false
	}
	b.WriteString("recorded_errors:\n")
	for i, errText := range task.Result.Errors {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, errText))
	}
	return true
}

func sortedNodeIDs(task *WorkOrder) []string {
	seen := make(map[string]struct{})
	for key := range task.NodeRuns {
		seen[key] = struct{}{}
	}
	for key := range task.NodeCheckpoints {
		seen[key] = struct{}{}
	}
	for key := range task.NodeSessions {
		seen[key] = struct{}{}
	}
	for key := range task.NodeBackends {
		seen[key] = struct{}{}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedNodeRunIDs(src map[string]orchestrator.NodeRunRecord) []string {
	keys := make([]string, 0, len(src))
	for key := range src {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedStringKeys(src map[string]string) []string {
	keys := make([]string, 0, len(src))
	for key := range src {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedNestedStringKeys(src map[string]map[string]string) []string {
	keys := make([]string, 0, len(src))
	for key := range src {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedArtifactRefKeys(src map[string]types.ArtifactRef) []string {
	keys := make([]string, 0, len(src))
	for key := range src {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedNestedArtifactRefKeys(src map[string]map[string]types.ArtifactRef) []string {
	keys := make([]string, 0, len(src))
	for key := range src {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func renderArtifactRef(ref types.ArtifactRef) string {
	parts := []string{}
	if ref.Backend != "" {
		parts = append(parts, "backend="+ref.Backend)
	}
	if ref.Ref != "" {
		parts = append(parts, "ref="+ref.Ref)
	}
	if ref.LocalPath != "" {
		parts = append(parts, "local="+filepath.Clean(ref.LocalPath))
	}
	if ref.SHA256 != "" {
		parts = append(parts, "sha256="+ref.SHA256)
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " | ")
}

func renderNodeRun(record orchestrator.NodeRunRecord) string {
	parts := []string{"status=" + valueOrDash(record.Status)}
	if record.WorkerName != "" {
		parts = append(parts, "worker="+record.WorkerName)
	}
	if record.AgentRole != "" {
		parts = append(parts, "role="+record.AgentRole)
	}
	if record.Backend != "" {
		parts = append(parts, "backend="+string(record.Backend))
	}
	if record.RequireSandbox {
		parts = append(parts, "sandbox_required=true")
	}
	if record.InputCheckpointID != "" {
		parts = append(parts, "input="+record.InputCheckpointID)
	}
	if record.OutputCheckpointID != "" {
		parts = append(parts, "output="+record.OutputCheckpointID)
	}
	if record.Recovered {
		parts = append(parts, "recovered="+path.Join(record.RecoverySource, record.RecoveryCheckpointID))
	}
	if record.Degraded {
		parts = append(parts, "degraded=true")
	}
	if record.Duration > 0 {
		parts = append(parts, "duration="+record.Duration.String())
	}
	if record.ArtifactCount > 0 {
		parts = append(parts, fmt.Sprintf("artifacts=%d", record.ArtifactCount))
	}
	if record.MemoryProposalCount > 0 {
		parts = append(parts, fmt.Sprintf("memory_proposals=%d", record.MemoryProposalCount))
	}
	if record.Error != "" {
		parts = append(parts, "error="+record.Error)
	}
	return strings.Join(parts, " | ")
}

func valueOrDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func sortedMemoryProposalNodeIDs(src map[string][]types.MemoryProposal) []string {
	keys := make([]string, 0, len(src))
	for key := range src {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
