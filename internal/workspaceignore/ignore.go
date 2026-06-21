package workspaceignore

import (
	"path/filepath"
	"strings"
)

var defaultPatterns = []string{
	".git/*",
	".gocache/*",
	".gomodcache/*",
	".tmp/*",
	"tmp/*",
	"node_modules/*",
	"memory-stores/*",
	"outputs/*",
	"_snapshots/*",
	"agent-hub.exe",
}

func DefaultPatterns() []string {
	return append([]string(nil), defaultPatterns...)
}

func MatchDefault(rel string) bool {
	return Match(rel, defaultPatterns)
}

func Match(rel string, patterns []string) bool {
	rel = filepath.ToSlash(filepath.Clean(strings.TrimSpace(rel)))
	rel = strings.TrimPrefix(rel, "./")
	if rel == "." || rel == "" {
		return false
	}
	for _, pattern := range patterns {
		pattern = filepath.ToSlash(filepath.Clean(strings.TrimSpace(pattern)))
		pattern = strings.TrimPrefix(pattern, "./")
		if pattern == "." || pattern == "" {
			continue
		}
		if matched, err := filepath.Match(pattern, rel); err == nil && matched {
			return true
		}
		if strings.HasSuffix(pattern, "/*") {
			prefix := strings.TrimSuffix(pattern, "/*")
			if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
				return true
			}
		}
	}
	return false
}
