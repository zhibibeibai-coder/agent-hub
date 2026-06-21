package tokenpolicy

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type Input struct {
	Role            string
	ConfiguredModel string
	History         []RunMetric
	Feedback        []UserFeedback
}

type RunMetric struct {
	Role           string
	NodeID         string
	Model          string
	Success        bool
	Degraded       bool
	Tokens         int
	DurationMillis int64
}

type UserFeedback struct {
	Role      string
	Model     string
	Sentiment string
	Reason    string
}

type Policy struct {
	MinSuccessfulRuns int
}

func New() Policy {
	return Policy{MinSuccessfulRuns: 2}
}

func (p Policy) Decide(input Input) types.TokenPolicyDecision {
	role := strings.TrimSpace(input.Role)
	if role == "" {
		return keep("missing role for token policy evidence")
	}
	stats := summarize(input.History, role)
	if len(stats) == 0 {
		return keep("no historical run metrics for role " + role)
	}

	avoided := negativeFeedbackModels(input.Feedback, role)
	best, ok := p.bestCandidate(stats, avoided)
	if !ok {
		return types.TokenPolicyDecision{
			Applied:               true,
			RetryPreference:       "semantic_review",
			ReplacementPreference: "consider_replacement",
			Reason:                "history for role " + role + " is failing or degraded; do not blindly retry",
			Evidence:              evidenceFromStats(stats, avoided),
		}
	}

	decision := types.TokenPolicyDecision{
		Applied:              best.model != "" && best.model != input.ConfiguredModel,
		ModelOverride:        best.model,
		CheckpointPreference: "reuse_successful_role_checkpoint",
		RetryPreference:      "standard_retry",
		Reason: fmt.Sprintf(
			"selected %s for role %s from %d successful runs; avg tokens=%d",
			best.model, role, best.successes, best.avgTokens(),
		),
		Evidence: evidenceFromStats(stats, avoided),
	}
	if decision.Applied && input.ConfiguredModel != "" {
		decision.Reason += "; overrides configured model " + input.ConfiguredModel
	}
	return decision
}

type modelStats struct {
	model     string
	runs      int
	successes int
	failures  int
	degraded  int
	tokens    int
	duration  int64
}

func summarize(history []RunMetric, role string) map[string]modelStats {
	stats := map[string]modelStats{}
	for _, run := range history {
		if strings.TrimSpace(run.Role) != role || strings.TrimSpace(run.Model) == "" {
			continue
		}
		s := stats[run.Model]
		s.model = run.Model
		s.runs++
		if run.Success && !run.Degraded {
			s.successes++
		} else {
			s.failures++
		}
		if run.Degraded {
			s.degraded++
		}
		s.tokens += maxInt(run.Tokens, 0)
		s.duration += maxInt64(run.DurationMillis, 0)
		stats[run.Model] = s
	}
	return stats
}

func (p Policy) bestCandidate(stats map[string]modelStats, avoided map[string]string) (modelStats, bool) {
	minRuns := p.MinSuccessfulRuns
	if minRuns <= 0 {
		minRuns = 1
	}
	var best modelStats
	found := false
	for model, s := range stats {
		if _, bad := avoided[model]; bad || s.successes < minRuns || s.failures > 0 {
			continue
		}
		if !found || s.avgTokens() < best.avgTokens() || (s.avgTokens() == best.avgTokens() && s.avgDuration() < best.avgDuration()) {
			best = s
			found = true
		}
	}
	return best, found
}

func negativeFeedbackModels(feedback []UserFeedback, role string) map[string]string {
	out := map[string]string{}
	for _, item := range feedback {
		if strings.TrimSpace(item.Role) != role || strings.TrimSpace(item.Model) == "" {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(item.Sentiment), "negative") {
			out[item.Model] = item.Reason
		}
	}
	return out
}

func evidenceFromStats(stats map[string]modelStats, avoided map[string]string) []types.TokenPolicyEvidence {
	models := make([]string, 0, len(stats))
	for model := range stats {
		models = append(models, model)
	}
	sort.Strings(models)
	evidence := make([]types.TokenPolicyEvidence, 0, len(models)+len(avoided))
	for _, model := range models {
		s := stats[model]
		evidence = append(evidence, types.TokenPolicyEvidence{
			Kind:           "history",
			Model:          model,
			Success:        s.failures == 0 && s.successes > 0,
			Degraded:       s.degraded > 0,
			Tokens:         s.avgTokens(),
			DurationMillis: s.avgDuration(),
		})
	}
	for model, reason := range avoided {
		evidence = append(evidence, types.TokenPolicyEvidence{Kind: "user_feedback", Model: model, Feedback: reason})
	}
	return evidence
}

func keep(reason string) types.TokenPolicyDecision {
	return types.TokenPolicyDecision{Reason: reason}
}

func (s modelStats) avgTokens() int {
	if s.runs == 0 {
		return 0
	}
	return s.tokens / s.runs
}

func (s modelStats) avgDuration() int64 {
	if s.runs == 0 {
		return 0
	}
	return s.duration / int64(s.runs)
}

func maxInt(v, min int) int {
	if v < min {
		return min
	}
	return v
}

func maxInt64(v, min int64) int64 {
	if v < min {
		return min
	}
	return v
}
