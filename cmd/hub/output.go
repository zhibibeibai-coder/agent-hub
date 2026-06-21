package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/pipeline"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func jsonNewEncoder(w io.Writer) *json.Encoder { return json.NewEncoder(w) }

func printReport(result *orchestrator.RunResult) {
	fmt.Println("\n=== FINAL REPORT ===")
	fmt.Println(result.FinalOutput)
}

func printSummary(result *orchestrator.RunResult, llmClient *llm.Client, pool *worker.Pool, hub *orchestrator.Hub, goal string) {
	fmt.Println("\n=== EXECUTION SUMMARY ===")
	for nodeID, output := range result.NodeOutput {
		fmt.Printf("  [%s] %d chars\n", nodeID, len(output))
	}
	if len(result.Errors) > 0 {
		fmt.Println("\nErrors:")
		for _, e := range result.Errors {
			fmt.Printf("  - %s\n", e)
		}
	}

	stats := llmClient.Stats()
	fmt.Printf("\nTotal requests: %v | Total tokens: %v | Failures: %v\n",
		stats["total_requests"], stats["total_tokens"], stats["failures"])

	m := pool.Metrics()
	fmt.Printf("Pool: %d dispatched, %d completed, %d failed, peak queue: %d\n",
		m.TotalDispatched.Load(), m.TotalCompleted.Load(), m.TotalFailed.Load(), m.PeakQueueDepth.Load())

	if result.SessionTree != "" {
		fmt.Println("\n=== SESSION TREE ===")
		fmt.Println(result.SessionTree)
		fmt.Printf("Snapshots: %d\n", len(hub.SessionStore().ListSnapshots()))
	}
}

func exportJSON(path string, result *orchestrator.RunResult, llmClient *llm.Client, pool *worker.Pool, hub *orchestrator.Hub) {
	m := pool.Metrics()
	e := map[string]any{
		"run_id":                 result.RunID,
		"goal":                   result.Goal,
		"session_id":             result.SessionID,
		"baseline_checkpoint_id": result.BaselineCheckpointID,
		"final_output":           result.FinalOutput,
		"node_output":            result.NodeOutput,
		"node_runs":              result.NodeRuns,
		"node_checkpoints":       result.NodeCheckpoints,
		"node_sessions":          result.NodeSessions,
		"node_backends":          result.NodeBackends,
		"artifacts":              result.Artifacts,
		"artifact_refs":          result.ArtifactRefs,
		"node_artifact_refs":     result.NodeArtifactRefs,
		"errors":                 result.Errors,
		"pool":                   map[string]any{"dispatched": m.TotalDispatched.Load(), "completed": m.TotalCompleted.Load(), "failed": m.TotalFailed.Load()},
		"llm":                    llmClient.Stats(),
		"session_tree":           hub.SessionStore().TreeString(),
		"snapshot_count":         len(hub.SessionStore().ListSnapshots()),
		"checkpoint_count":       len(hub.SessionStore().ListCheckpoints()),
		"executed_at":            time.Now().Format(time.RFC3339),
	}
	data, _ := json.MarshalIndent(e, "", "  ")
	_ = os.WriteFile(path, data, 0644)
	fmt.Printf("\nState exported: %s\n", path)
}

func printPipelineResult(result *pipeline.PipelineResult, stageCount int) {
	fmt.Println("\n=== FINAL DELIVERABLE ===")
	fmt.Println(result.FinalOutput)
	fmt.Println("\n=== PIPELINE SUMMARY ===")
	fmt.Printf("Status: %v | Stages: %d/%d | Duration: %v\n",
		result.Success, result.CompletedStages, stageCount, result.Duration.Round(time.Second))
	for name, output := range result.StageOutput {
		fmt.Printf("  [%s] %d chars\n", name, len(output))
	}
	if len(result.GateResults) > 0 {
		fmt.Println("\nGate reviews:")
		for _, g := range result.GateResults {
			status := "PASS"
			if !g.Accepted {
				status = "REVISE"
			}
			fmt.Printf("  %s %s (attempt %d, score: %d/100)\n", status, g.Stage, g.Attempt+1, g.Score)
		}
	}
	if result.Acceptance != nil {
		fmt.Printf("\nAcceptance: %s | Score: %d/35 | Experiment Reproducibility: %d/5\n",
			result.Acceptance.Verdict, result.Acceptance.Score, result.Acceptance.ReproducibilityScore)
	}
	if len(result.Artifacts) > 0 {
		fmt.Println("\nArtifacts:")
		for name, path := range result.Artifacts {
			fmt.Printf("  %s: %s\n", name, path)
		}
	}
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
