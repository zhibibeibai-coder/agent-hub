package receptionist

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRenderWorkOrderAnswerShowsFailureArtifactsAndLineage(t *testing.T) {
	task := &WorkOrder{
		ID:                   7,
		RunID:                "run-7",
		Status:               "failed",
		Err:                  "sandbox unavailable",
		SessionID:            "session-7",
		BaselineCheckpointID: "ckpt-0",
		Artifacts:            map[string]string{"report": "outputs/report.md"},
		NodeCheckpoints:      map[string]string{"experiment": "ckpt-1"},
		NodeSessions:         map[string]string{"experiment": "session-7/experiment"},
		NodeBackends:         map[string]types.BackendType{"experiment": types.BackendSandbox},
		NodeRuns: map[string]orchestrator.NodeRunRecord{"experiment": {
			RunID:                "run-7",
			NodeID:               "experiment",
			TaskID:               "task-experiment",
			AgentRole:            "experimenter",
			WorkerName:           "sandbox-worker-1",
			Status:               "failed",
			Backend:              types.BackendSandbox,
			RequireSandbox:       true,
			InputCheckpointID:    "ckpt-0",
			OutputCheckpointID:   "ckpt-1",
			Recovered:            true,
			RecoverySource:       "smartest",
			RecoveryCheckpointID: "ckpt-smart",
			Degraded:             true,
			FallbackReason:       "sandbox unavailable",
			Error:                "process exited 1",
			ArtifactCount:        1,
			MemoryProposalCount:  1,
		}},
		NodeArtifacts: map[string]map[string]string{"experiment": {"raw": "outputs/experiment-results.csv"}},
		NodeMemoryProposals: map[string][]types.MemoryProposal{"experiment": {{
			Kind:           "pattern",
			ContentSummary: "sandbox workers emit proposals only",
			WhyReusable:    "guards memory governance",
		}}},
		MemoryReviews: []types.MemoryReviewResult{{
			ProposalID: "memprop-1",
			Approved:   true,
			Reason:     "approved by coordinator",
			MemoryID:   "mem-1",
			MemoryPath: "experiment/memprop-1.md",
		}},
		Result: &orchestrator.RunResult{Errors: []string{"experiment: process exited 1"}},
	}

	explanation := RenderWorkOrderAnswer(task, DeskActionExplainTask)
	if !strings.Contains(explanation, "sandbox unavailable") || !strings.Contains(explanation, "recorded_errors") {
		t.Fatalf("explanation missing failure context:\n%s", explanation)
	}

	artifacts := RenderWorkOrderAnswer(task, DeskActionShowArtifacts)
	if !strings.Contains(artifacts, "Artifacts for task #7") ||
		!strings.Contains(artifacts, "top_level") ||
		!strings.Contains(artifacts, "node_artifacts") ||
		!strings.Contains(artifacts, "experiment-results.csv") {
		t.Fatalf("artifact answer missing refs:\n%s", artifacts)
	}

	lineage := RenderWorkOrderAnswer(task, DeskActionShowCheckpoints)
	if !strings.Contains(lineage, "run_id: run-7") ||
		!strings.Contains(lineage, "baseline_checkpoint: ckpt-0") ||
		!strings.Contains(lineage, "checkpoint=ckpt-1") ||
		!strings.Contains(lineage, "backend=sandbox") ||
		!strings.Contains(lineage, "node_runs") ||
		!strings.Contains(lineage, "worker=sandbox-worker-1") ||
		!strings.Contains(lineage, "sandbox_required=true") ||
		!strings.Contains(lineage, "recovered=smartest/ckpt-smart") ||
		!strings.Contains(lineage, "degraded=true") ||
		!strings.Contains(lineage, "artifacts=1") ||
		!strings.Contains(lineage, "memory_proposals=1") ||
		!strings.Contains(lineage, "memory_proposals") ||
		!strings.Contains(lineage, "memory_reviews") ||
		!strings.Contains(lineage, "approved by coordinator") {
		t.Fatalf("lineage answer missing checkpoint refs:\n%s", lineage)
	}

	failures := RenderWorkOrderAnswer(task, DeskActionShowFailures)
	if !strings.Contains(failures, "Failure trace for task #7") || !strings.Contains(failures, "experiment: process exited 1") {
		t.Fatalf("failure answer missing recorded errors:\n%s", failures)
	}
}

func TestRenderWorkOrderExplanationCompletedWithErrorsNeedsInspection(t *testing.T) {
	task := &WorkOrder{
		ID:      8,
		Status:  "completed",
		Summary: "Completed with 1 recorded errors across 0 nodes.",
		Result:  &orchestrator.RunResult{Errors: []string{"code: no worker available; launch_request=req-1"}},
	}

	explanation := RenderWorkOrderAnswer(task, DeskActionExplainTask)
	if !strings.Contains(explanation, "completed with recorded errors") ||
		!strings.Contains(explanation, "launch_request=req-1") ||
		strings.Contains(explanation, "completed successfully") {
		t.Fatalf("completed-with-errors explanation should preserve inspection context:\n%s", explanation)
	}
}
