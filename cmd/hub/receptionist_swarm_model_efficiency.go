package main

import (
	"fmt"
	"sort"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

type swarmModelEfficiencyStats struct {
	profiles              int
	tokenTrackedModels    int
	lowestAvgTokenModel   string
	lowestAvgTokens       int
	successTrackedModels  int
	highestSuccessModel   string
	highestSuccessRatePct int
}

type swarmModelEfficiencyProfile struct {
	runs      int
	tokens    int
	terminals int
	successes int
}

func (s *receptionistShell) renderSwarmModelEfficiencyLine() string {
	if s.store == nil {
		return "model_efficiency=unavailable\n"
	}
	stats := summarizeSwarmModelEfficiency(s.store.Snapshot())
	return fmt.Sprintf(
		"model_efficiency_profiles=%d | token_tracked_models=%d | lowest_avg_token_model=%s | lowest_avg_tokens=%d | success_tracked_models=%d | highest_success_model=%s | highest_success_rate_pct=%d | scope=local_ledger_proxy\n",
		stats.profiles,
		stats.tokenTrackedModels,
		valueOrNone(stats.lowestAvgTokenModel),
		stats.lowestAvgTokens,
		stats.successTrackedModels,
		valueOrNone(stats.highestSuccessModel),
		stats.highestSuccessRatePct,
	)
}

func summarizeSwarmModelEfficiency(snapshot receptionistpolicy.WorkOrderSnapshot) swarmModelEfficiencyStats {
	profiles := make(map[string]swarmModelEfficiencyProfile)
	for _, task := range snapshot.Tasks {
		if task == nil {
			continue
		}
		for _, run := range task.NodeRuns {
			model := compactSwarmModelName(run.Model)
			if model == "" {
				continue
			}
			profile := profiles[model]
			profile.runs++
			if run.Tokens > 0 {
				profile.tokens += run.Tokens
			}
			if terminal, success := terminalRunStatus(run.Status, run.Success); terminal {
				profile.terminals++
				if success {
					profile.successes++
				}
			}
			profiles[model] = profile
		}
	}

	stats := swarmModelEfficiencyStats{profiles: len(profiles)}
	for _, model := range sortedModelNames(profiles) {
		profile := profiles[model]
		if profile.tokens > 0 && profile.runs > 0 {
			avg := profile.tokens / profile.runs
			stats.tokenTrackedModels++
			if stats.lowestAvgTokenModel == "" || avg < stats.lowestAvgTokens ||
				(avg == stats.lowestAvgTokens && model < stats.lowestAvgTokenModel) {
				stats.lowestAvgTokenModel = model
				stats.lowestAvgTokens = avg
			}
		}
		if profile.terminals > 0 {
			rate := profile.successes * 100 / profile.terminals
			stats.successTrackedModels++
			if stats.highestSuccessModel == "" || rate > stats.highestSuccessRatePct ||
				(rate == stats.highestSuccessRatePct && model < stats.highestSuccessModel) {
				stats.highestSuccessModel = model
				stats.highestSuccessRatePct = rate
			}
		}
	}
	return stats
}

func sortedModelNames(profiles map[string]swarmModelEfficiencyProfile) []string {
	names := make([]string, 0, len(profiles))
	for name := range profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func terminalRunStatus(status string, success bool) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "completed":
		return true, true
	case "failed":
		return true, false
	default:
		if success {
			return true, true
		}
		return false, false
	}
}

func compactSwarmModelName(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, "|", "/")
	if len(value) > 64 {
		return value[:64] + "..."
	}
	return value
}

func valueOrNone(value string) string {
	if strings.TrimSpace(value) == "" {
		return "none"
	}
	return value
}
