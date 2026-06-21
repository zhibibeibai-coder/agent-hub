package pipeline

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/artifact"
	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type Pipeline struct {
	Name   string  `yaml:"name"`
	Stages []Stage `yaml:"stages"`
}

type Stage struct {
	Name         string     `yaml:"name"`
	Description  string     `yaml:"description"`
	AgentRole    string     `yaml:"agent_role"`
	SystemPrompt string     `yaml:"system_prompt,omitempty"`
	MaxRetries   int        `yaml:"max_retries"`
	DAG          *types.DAG `yaml:"dag,omitempty"`
	Gate         *GateSpec  `yaml:"gate,omitempty"`
}

type GateSpec struct {
	Type      string   `yaml:"type"`
	Prompt    string   `yaml:"prompt"`
	Threshold int      `yaml:"threshold"`
	Criteria  []string `yaml:"criteria"`
}

type Engine struct {
	hub         *orchestrator.Hub
	llmClient   *llm.Client
	coordinator *coordinator.DefaultCoordinator
}

func NewEngine(hub *orchestrator.Hub, llmClient *llm.Client, c *coordinator.DefaultCoordinator) *Engine {
	return &Engine{hub: hub, llmClient: llmClient, coordinator: c}
}

type PipelineResult struct {
	RunID               string                                  `json:"run_id,omitempty"`
	Pipeline            string                                  `json:"pipeline"`
	Goal                string                                  `json:"goal"`
	StageOutput         map[string]string                       `json:"stage_output"`
	NodeOutput          map[string]string                       `json:"node_output,omitempty"`
	NodeRuns            map[string]orchestrator.NodeRunRecord   `json:"node_runs,omitempty"`
	NodeCheckpoints     map[string]string                       `json:"node_checkpoints,omitempty"`
	NodeSessions        map[string]string                       `json:"node_sessions,omitempty"`
	NodeBackends        map[string]types.BackendType            `json:"node_backends,omitempty"`
	NodeArtifacts       map[string]map[string]string            `json:"node_artifacts,omitempty"`
	NodeArtifactRefs    map[string]map[string]types.ArtifactRef `json:"node_artifact_refs,omitempty"`
	NodeMemoryProposals map[string][]types.MemoryProposal       `json:"node_memory_proposals,omitempty"`
	MemoryReviews       []types.MemoryReviewResult              `json:"memory_reviews,omitempty"`
	Artifacts           map[string]string                       `json:"artifacts,omitempty"`
	ArtifactRefs        map[string]types.ArtifactRef            `json:"artifact_refs,omitempty"`
	GateResults         []GateResult                            `json:"gate_results"`
	CoordDecisions      []CoordDecision                         `json:"coord_decisions"`
	FinalOutput         string                                  `json:"final_output"`
	Acceptance          *PaperAcceptance                        `json:"acceptance,omitempty"`
	LastFeedback        string                                  `json:"last_feedback,omitempty"`
	Errors              []string                                `json:"errors,omitempty"`
	FailedAt            string                                  `json:"failed_at,omitempty"`
	CompletedStages     int                                     `json:"completed_stages"`
	Success             bool                                    `json:"success"`
	StartedAt           time.Time                               `json:"started_at"`
	Duration            time.Duration                           `json:"duration"`
}

type GateResult struct {
	Stage    string `json:"stage"`
	Attempt  int    `json:"attempt"`
	Accepted bool   `json:"accepted"`
	Score    int    `json:"score"`
	Feedback string `json:"feedback"`
}

type CoordDecision struct {
	Stage    string `json:"stage"`
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// Run executes the entire pipeline with Coordinator-driven session management.
func (e *Engine) Run(ctx context.Context, p *Pipeline, goal string) (*PipelineResult, error) {
	return e.RunWithOptions(ctx, p, goal, orchestrator.RunOptions{})
}

func (e *Engine) RunWithOptions(ctx context.Context, p *Pipeline, goal string, opts orchestrator.RunOptions) (*PipelineResult, error) {
	result := &PipelineResult{
		Pipeline:            p.Name,
		Goal:                goal,
		StageOutput:         make(map[string]string),
		NodeOutput:          make(map[string]string),
		NodeRuns:            make(map[string]orchestrator.NodeRunRecord),
		NodeCheckpoints:     make(map[string]string),
		NodeSessions:        make(map[string]string),
		NodeBackends:        make(map[string]types.BackendType),
		NodeArtifacts:       make(map[string]map[string]string),
		NodeArtifactRefs:    make(map[string]map[string]types.ArtifactRef),
		NodeMemoryProposals: make(map[string][]types.MemoryProposal),
		Artifacts:           make(map[string]string),
		ArtifactRefs:        make(map[string]types.ArtifactRef),
		CoordDecisions:      make([]CoordDecision, 0),
		StartedAt:           time.Now(),
	}

	fmt.Printf("\n=== PIPELINE: %s (%d stages) ===\n", p.Name, len(p.Stages))
	fmt.Printf("Goal: %s\n", truncateStr(goal, 45))

	var accumulatedContext strings.Builder

	for stageIdx, stage := range p.Stages {
		stageNum := stageIdx + 1
		fmt.Printf("\n--- Stage %d/%d: %s ---\n", stageNum, len(p.Stages), stage.Name)
		fmt.Printf("%s\n", stage.Description)

		maxRetries := stage.MaxRetries
		if maxRetries <= 0 {
			maxRetries = 3
		}

		var stageOutput string
		var err error

		for attempt := 0; attempt <= maxRetries; attempt++ {
			if attempt > 0 {
				fmt.Printf("[retry %d/%d] %s\n", attempt, maxRetries, truncateStr(result.LastFeedback, 80))
			}

			stageInput := goal
			if accumulatedContext.Len() > 0 {
				stageInput += "\n\n--- Previous Stage Outputs ---\n" + accumulatedContext.String()
			}
			if attempt > 0 && result.LastFeedback != "" {
				stageInput += "\n\n--- Revision Request ---\n" + result.LastFeedback
			}

			if stage.DAG != nil {
				dagResult, dagErr := e.hub.RunDAGWithOptions(ctx, stage.DAG, opts)
				if dagErr != nil {
					err = dagErr
					break
				}
				stageOutput = dagResult.FinalOutput
				if mergeErr := result.absorbRunResult(stage.Name, attempt, dagResult); mergeErr != nil {
					err = mergeErr
					break
				}
			} else {
				stageDAG, buildErr := e.buildStageDAG(stage, stageInput)
				if buildErr != nil {
					err = buildErr
					break
				}
				dagResult, dagErr := e.hub.RunDAGWithOptions(ctx, stageDAG, opts)
				if dagErr != nil {
					err = dagErr
					break
				}
				stageOutput = dagResult.FinalOutput
				if mergeErr := result.absorbRunResult(stage.Name, attempt, dagResult); mergeErr != nil {
					err = mergeErr
					break
				}
			}

			if stage.Gate == nil || stage.Gate.Type == "none" {
				break
			}

			gateEval := e.evaluateGate(ctx, stage, stageOutput, accumulatedContext.String())
			result.GateResults = append(result.GateResults, GateResult{
				Stage:    stage.Name,
				Attempt:  attempt,
				Accepted: gateEval.Accepted,
				Score:    gateEval.Score,
				Feedback: gateEval.Feedback,
			})

			if gateEval.Accepted {
				fmt.Printf("Gate PASSED (score: %d/100)\n", gateEval.Score)
				break
			}

			coordInput := coordinator.ReviewInput{
				CurrentStage:     stage.Name,
				Goal:             goal,
				GatePassed:       false,
				GateScore:        gateEval.Score,
				GateThreshold:    stage.Gate.Threshold,
				FailedAttempts:   attempt + 1,
				TotalAttempts:    attempt + 1,
				MaxRetries:       maxRetries,
				SessionStore:     e.hub.SessionStore(),
				StageAccumulator: accumulatedContext.String(),
			}

			decision := e.coordinator.SelfReview(ctx, coordInput)
			result.CoordDecisions = append(result.CoordDecisions, CoordDecision{
				Stage:    stage.Name,
				Decision: string(decision.Decision),
				Reason:   decision.Reason,
			})

			fmt.Printf("Coordinator: %s - %s\n", decision.Decision, decision.Reason)

			switch decision.Decision {
			case coordinator.DecideForkRetry:
				result.LastFeedback = decision.RevisedPrompt

			case coordinator.DecideRollback:
				if decision.ForkFromID != "" {
					node := e.hub.SessionStore().GetNode(decision.ForkFromID)
					if node != nil && node.HasSnapshot() {
						result.LastFeedback = fmt.Sprintf(
							"ROLLBACK to snapshot %s.\nPrior knowledge: %s\n\nRevised prompt: %s",
							decision.ForkFromID,
							truncateStr(node.State.History[len(node.State.History)-1].Content, 500),
							decision.RevisedPrompt)
						fmt.Printf("Rolled back to session %s (%d tokens prior)\n",
							decision.ForkFromID, node.State.TokensUsed)
					}
				} else {
					result.LastFeedback = decision.RevisedPrompt
				}

			case coordinator.DecideCloneRestart:
				if decision.ForkFromID != "" {
					newSID, forkErr := e.hub.SessionStore().CloneSession(decision.ForkFromID, decision.RevisedGoal)
					if forkErr == nil {
						fmt.Printf("Cloned from %s to %s\n", decision.ForkFromID, newSID)
						goal = decision.RevisedGoal
						result.Goal = goal
					}
				}
				result.LastFeedback = decision.RevisedPrompt

			case coordinator.DecideGiveUp:
				fmt.Printf("Coordinator gave up; accepting best available\n")
				stageOutput += fmt.Sprintf("\n\n[Coordinator GAVE_UP after %d attempts. Manual review recommended.]", attempt+1)
				break

			default:
				result.LastFeedback = gateEval.Feedback
			}

			if decision.Decision == coordinator.DecideGiveUp {
				break
			}
		}

		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("stage %s: %v", stage.Name, err))
			result.FailedAt = stage.Name
			break
		}

		result.StageOutput[stage.Name] = stageOutput
		accumulatedContext.WriteString(fmt.Sprintf("\n\n====== %s ======\n%s\n", stage.Name, stageOutput))
		result.CompletedStages++
		fmt.Printf("completed (%d chars)\n", len(stageOutput))
	}

	if len(p.Stages) > 0 {
		result.FinalOutput = result.StageOutput[p.Stages[len(p.Stages)-1].Name]
	}

	if isSciencePaperPipeline(p) && len(result.Errors) == 0 {
		bundle, err := e.BuildPaperArtifactBundle(ctx, goal, result)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("paper artifact bundle: %v", err))
			result.FailedAt = "paper-artifacts"
		} else {
			if mergeErr := mergeStringMapStrict(result.Artifacts, "", bundle.Artifacts); mergeErr != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("paper artifact bundle refs: %v", mergeErr))
				result.FailedAt = "paper-artifacts"
			}
			if mergeErr := mergeArtifactRefMapStrict(result.ArtifactRefs, "", bundle.ArtifactRefs); mergeErr != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("paper artifact bundle structured refs: %v", mergeErr))
				result.FailedAt = "paper-artifacts"
			}
			result.Acceptance = &bundle.Acceptance
			result.FinalOutput = bundle.PaperMarkdown
			result.StageOutput["paper_artifacts"] = bundle.SummaryMarkdown
		}
	}

	result.Duration = time.Since(result.StartedAt)

	if result.CompletedStages == len(p.Stages) && len(result.Errors) == 0 {
		result.Success = true
		fmt.Printf("\n=== PIPELINE COMPLETE - %d/%d stages in %v ===\n", result.CompletedStages, len(p.Stages), result.Duration.Round(time.Second))
		fmt.Printf("Coordinator decisions: %d\n", len(result.CoordDecisions))
	} else {
		fmt.Printf("\n=== PIPELINE INCOMPLETE - %d/%d (failed: %s) ===\n", result.CompletedStages, len(p.Stages), result.FailedAt)
	}

	return result, nil
}

func (e *Engine) buildStageDAG(stage Stage, input string) (*types.DAG, error) {
	nodeID := safeStageNodeID(stage.Name)
	role := strings.TrimSpace(stage.AgentRole)
	if role == "" {
		role = "researcher"
	}

	agent := e.agentForRole(role)
	if strings.TrimSpace(stage.SystemPrompt) != "" {
		agent.SystemPrompt = stage.SystemPrompt
	}
	if stage.MaxRetries > 0 {
		agent.MaxRetries = stage.MaxRetries
	}

	description := strings.TrimSpace(stage.Description)
	if description == "" {
		description = "Run pipeline stage " + stage.Name
	}

	return &types.DAG{
		Name: stage.Name,
		Nodes: []*types.Node{{
			ID: nodeID,
			Task: types.Task{
				ID:    nodeID,
				Goal:  description,
				Input: input,
				Agent: agent,
			},
		}},
	}, nil
}

func (e *Engine) agentForRole(role string) types.AgentSpec {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		role = "researcher"
	}
	if e != nil && e.coordinator != nil {
		for _, agent := range e.coordinator.Roster() {
			if strings.EqualFold(agent.Role, role) {
				return agent
			}
		}
	}
	return types.AgentSpec{
		Name:         role,
		Role:         role,
		SystemPrompt: fmt.Sprintf("You are a %s. Complete the assigned pipeline stage thoroughly.", role),
		MaxRetries:   1,
	}
}

func safeStageNodeID(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "stage"
	}
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	id := strings.Trim(b.String(), "_")
	if id == "" {
		return "stage"
	}
	return id
}

func isSciencePaperPipeline(p *Pipeline) bool {
	name := strings.ToLower(p.Name)
	if strings.Contains(name, "science") || strings.Contains(name, "paper") || strings.Contains(name, "璁烘枃") {
		return true
	}
	hasWrite, hasPolish := false, false
	for _, stage := range p.Stages {
		switch strings.ToLower(stage.Name) {
		case "write":
			hasWrite = true
		case "polish", "review":
			hasPolish = true
		}
	}
	return hasWrite && hasPolish
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func (r *PipelineResult) absorbRunResult(stage string, attempt int, run *orchestrator.RunResult) error {
	if r == nil || run == nil {
		return nil
	}
	if r.RunID == "" && run.RunID != "" {
		r.RunID = run.RunID
	}
	prefix := stage
	if attempt > 0 {
		prefix = fmt.Sprintf("%s#retry-%d", stage, attempt)
	}
	if err := mergeStringMapStrict(r.NodeOutput, prefix, run.NodeOutput); err != nil {
		return err
	}
	if err := mergeNodeRunMapStrict(r.NodeRuns, prefix, run.NodeRuns); err != nil {
		return err
	}
	if err := mergeStringMapStrict(r.NodeCheckpoints, prefix, run.NodeCheckpoints); err != nil {
		return err
	}
	if err := mergeStringMapStrict(r.NodeSessions, prefix, run.NodeSessions); err != nil {
		return err
	}
	if err := mergeBackendMapStrict(r.NodeBackends, prefix, run.NodeBackends); err != nil {
		return err
	}
	if err := mergeNestedStringMapStrict(r.NodeArtifacts, prefix, run.NodeArtifacts); err != nil {
		return err
	}
	if err := mergeNestedArtifactRefMapStrict(r.NodeArtifactRefs, prefix, run.NodeArtifactRefs); err != nil {
		return err
	}
	if err := mergeMemoryProposalMapStrict(r.NodeMemoryProposals, prefix, run.NodeMemoryProposals); err != nil {
		return err
	}
	if err := mergeStringMapStrict(r.Artifacts, prefix, run.Artifacts); err != nil {
		return err
	}
	if err := mergeArtifactRefMapStrict(r.ArtifactRefs, prefix, run.ArtifactRefs); err != nil {
		return err
	}
	if run.SessionID != "" {
		if err := setStringStrict(r.NodeSessions, prefix+"/_run", run.SessionID); err != nil {
			return err
		}
	}
	if run.BaselineCheckpointID != "" {
		if err := setStringStrict(r.NodeCheckpoints, prefix+"/_baseline", run.BaselineCheckpointID); err != nil {
			return err
		}
	}
	if len(run.MemoryReviews) > 0 {
		r.MemoryReviews = append(r.MemoryReviews, run.MemoryReviews...)
	}
	return nil
}

func mergeStringMapStrict(dst map[string]string, prefix string, src map[string]string) error {
	for key, value := range src {
		mergedKey := namespacedKey(prefix, key)
		if err := setStringStrict(dst, mergedKey, value); err != nil {
			return err
		}
	}
	return nil
}

func mergeArtifactRefMapStrict(dst map[string]types.ArtifactRef, prefix string, src map[string]types.ArtifactRef) error {
	if len(src) == 0 {
		return nil
	}
	if dst == nil {
		return fmt.Errorf("artifact ref map is not initialized")
	}
	for key, value := range src {
		mergedKey := namespacedKey(prefix, key)
		value.Name = mergedKey
		if prefix != "" {
			value.Namespace = namespacedKey(prefix, value.Namespace)
		}
		if existing, ok := dst[mergedKey]; ok && !reflect.DeepEqual(existing, value) {
			return fmt.Errorf("pipeline namespace conflict on %s", mergedKey)
		}
		dst[mergedKey] = value
	}
	return nil
}

func mergeNodeRunMapStrict(dst map[string]orchestrator.NodeRunRecord, prefix string, src map[string]orchestrator.NodeRunRecord) error {
	if len(src) == 0 {
		return nil
	}
	if dst == nil {
		return fmt.Errorf("node run map is not initialized")
	}
	for key, value := range src {
		mergedKey := namespacedKey(prefix, key)
		value.NodeID = mergedKey
		if existing, ok := dst[mergedKey]; ok && !reflect.DeepEqual(existing, value) {
			return fmt.Errorf("pipeline namespace conflict on %s", mergedKey)
		}
		dst[mergedKey] = value
	}
	return nil
}

func setStringStrict(dst map[string]string, key, value string) error {
	if existing, ok := dst[key]; ok && existing != value {
		return fmt.Errorf("pipeline namespace conflict on %s", key)
	}
	dst[key] = value
	return nil
}

func mergeBackendMapStrict(dst map[string]types.BackendType, prefix string, src map[string]types.BackendType) error {
	for key, value := range src {
		mergedKey := namespacedKey(prefix, key)
		if existing, ok := dst[mergedKey]; ok && existing != value {
			return fmt.Errorf("pipeline namespace conflict on %s", mergedKey)
		}
		dst[mergedKey] = value
	}
	return nil
}

func mergeNestedStringMapStrict(dst map[string]map[string]string, prefix string, src map[string]map[string]string) error {
	for key, value := range src {
		mergedKey := namespacedKey(prefix, key)
		if existing, ok := dst[mergedKey]; ok {
			for childKey, childValue := range value {
				if existing[childKey] != childValue {
					return fmt.Errorf("pipeline namespace conflict on %s/%s", mergedKey, childKey)
				}
			}
			continue
		}
		dst[mergedKey] = cloneStringMap(value)
	}
	return nil
}

func mergeNestedArtifactRefMapStrict(dst map[string]map[string]types.ArtifactRef, prefix string, src map[string]map[string]types.ArtifactRef) error {
	if len(src) == 0 {
		return nil
	}
	if dst == nil {
		return fmt.Errorf("nested artifact ref map is not initialized")
	}
	for key, value := range src {
		mergedKey := namespacedKey(prefix, key)
		namespacedValue := namespaceNodeArtifactRefs(mergedKey, value)
		if existing, ok := dst[mergedKey]; ok {
			for childKey, childValue := range namespacedValue {
				if existingRef, exists := existing[childKey]; exists && existingRef != childValue {
					return fmt.Errorf("pipeline namespace conflict on %s/%s", mergedKey, childKey)
				}
				existing[childKey] = childValue
			}
			continue
		}
		dst[mergedKey] = artifact.CloneRefs(namespacedValue)
	}
	return nil
}

func namespaceNodeArtifactRefs(nodeID string, refs map[string]types.ArtifactRef) map[string]types.ArtifactRef {
	if len(refs) == 0 {
		return nil
	}
	out := make(map[string]types.ArtifactRef, len(refs))
	for key, ref := range refs {
		if ref.Name == "" || ref.Name == key || strings.HasSuffix(ref.Name, "/"+key) {
			ref.Name = key
		}
		ref.Namespace = nodeID
		out[key] = ref
	}
	return out
}

func mergeMemoryProposalMapStrict(dst map[string][]types.MemoryProposal, prefix string, src map[string][]types.MemoryProposal) error {
	if len(src) == 0 {
		return nil
	}
	if dst == nil {
		return fmt.Errorf("memory proposal map is not initialized")
	}
	for key, value := range src {
		mergedKey := namespacedKey(prefix, key)
		if _, exists := dst[mergedKey]; exists {
			return fmt.Errorf("pipeline namespace conflict on %s", mergedKey)
		}
		dst[mergedKey] = append([]types.MemoryProposal(nil), value...)
	}
	return nil
}

func namespacedKey(prefix, key string) string {
	if prefix == "" {
		return key
	}
	if key == "" {
		return prefix
	}
	return prefix + "/" + key
}

func cloneStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}
