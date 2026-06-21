package session

import (
	"sort"
	"strings"
)

func stateEvidenceText(state *State) string {
	if state == nil {
		return ""
	}
	return joinedMapValues(state.TaskResults)
}

func checkpointEvidenceText(cp *Checkpoint) string {
	if cp == nil {
		return ""
	}
	parts := []string{joinedMapValues(cp.TaskResults)}
	for name, ref := range cp.ArtifactRefs {
		parts = append(parts, name, ref.Name, ref.Ref)
	}
	for _, proposal := range cp.MemoryProposals {
		parts = append(parts, proposal.Kind, proposal.ContentSummary, proposal.WhyReusable)
	}
	return strings.Join(parts, " ")
}

func joinedMapValues(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(values)*2)
	for _, key := range keys {
		parts = append(parts, key, values[key])
	}
	return strings.Join(parts, " ")
}

func goalFitScore(goal, evidence string) int {
	goalTerms := significantTerms(goal)
	if len(goalTerms) == 0 || strings.TrimSpace(evidence) == "" {
		return 0
	}
	evidenceTerms := significantTerms(evidence)
	if len(evidenceTerms) == 0 {
		return 0
	}
	matches := 0
	for term := range goalTerms {
		if _, ok := evidenceTerms[term]; ok {
			matches++
		}
	}
	return minInt(matches, 8)
}

func significantTerms(text string) map[string]struct{} {
	terms := make(map[string]struct{})
	for _, field := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		field = strings.TrimSpace(field)
		if len(field) < 4 || isWeakGoalTerm(field) {
			continue
		}
		terms[field] = struct{}{}
	}
	return terms
}

func isWeakGoalTerm(term string) bool {
	switch term {
	case "with", "from", "that", "this", "into", "only", "should", "would", "could", "have":
		return true
	default:
		return false
	}
}
