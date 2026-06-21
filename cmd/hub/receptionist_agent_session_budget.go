package main

import (
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func renderAgentSessionBudgetLine(entries []agentSessionEntry, current string, smartest *session.Node) string {
	retain := retainAgentSessionIDs(entries, current, smartest)
	candidates := trimCandidateSessionIDs(entries, retain)
	var parts []string
	if len(retain) > 0 {
		parts = append(parts, "retain_sessions="+strings.Join(retain, ","))
	}
	if len(candidates) > 0 {
		parts = append(parts, "trim_candidates="+strings.Join(candidates, ","))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " | ") + "\n"
}

func retainAgentSessionIDs(entries []agentSessionEntry, current string, smartest *session.Node) []string {
	keep := make(map[string]bool)
	if strings.TrimSpace(current) != "" {
		keep[current] = true
	}
	if smartest != nil && strings.TrimSpace(smartest.ID) != "" {
		keep[smartest.ID] = true
	}
	ordered := append([]agentSessionEntry(nil), entries...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return sessionTokenCount(ordered[i]) > sessionTokenCount(ordered[j])
	})
	for _, entry := range ordered {
		if len(keep) >= targetAgentSessionLimit {
			break
		}
		keep[entry.id] = true
	}
	return sortedSessionIDs(keep)
}

func trimCandidateSessionIDs(entries []agentSessionEntry, retain []string) []string {
	keep := make(map[string]bool, len(retain))
	for _, id := range retain {
		keep[id] = true
	}
	var candidates []string
	for _, entry := range entries {
		if !keep[entry.id] {
			candidates = append(candidates, entry.id)
		}
	}
	sort.Strings(candidates)
	return candidates
}

func sessionTokenCount(entry agentSessionEntry) int {
	if entry.node == nil || entry.node.State == nil {
		return 0
	}
	return entry.node.State.TokensUsed
}

func sortedSessionIDs(values map[string]bool) []string {
	ids := make([]string, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
