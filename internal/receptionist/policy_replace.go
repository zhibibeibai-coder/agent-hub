package receptionist

import (
	"regexp"
	"strconv"
	"strings"
)

var replaceActionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\breplace\s+node\s+([A-Za-z0-9_.:-]+)\s+in\s+(?:task|work\s*order|#)\s*(\d+)\s+with\s+(.+)$`),
	regexp.MustCompile(`(?i)\breplace\s+(?:task|work\s*order|#)\s*(\d+)\s+node\s+([A-Za-z0-9_.:-]+)\s+with\s+(.+)$`),
}

func parseReplaceDeskAction(line string) (DeskAction, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || !strings.Contains(strings.ToLower(trimmed), "replace") {
		return DeskAction{}, false
	}
	for i, pattern := range replaceActionPatterns {
		matches := pattern.FindStringSubmatch(trimmed)
		if len(matches) != 4 {
			continue
		}
		taskID, nodeID, goal, ok := replaceActionParts(i, matches)
		if !ok {
			return DeskAction{}, false
		}
		return DeskAction{
			Kind:            DeskActionReplace,
			TaskID:          taskID,
			NodeID:          nodeID,
			ReplacementGoal: goal,
		}, true
	}
	return DeskAction{}, false
}

func replaceActionParts(patternIndex int, matches []string) (int, string, string, bool) {
	nodeID := strings.TrimSpace(matches[1])
	taskText := strings.TrimSpace(matches[2])
	goal := strings.TrimSpace(matches[3])
	if patternIndex == 1 {
		taskText = strings.TrimSpace(matches[1])
		nodeID = strings.TrimSpace(matches[2])
	}
	taskID, err := strconv.Atoi(taskText)
	if err != nil || taskID <= 0 || nodeID == "" || goal == "" {
		return 0, "", "", false
	}
	return taskID, nodeID, goal, true
}
