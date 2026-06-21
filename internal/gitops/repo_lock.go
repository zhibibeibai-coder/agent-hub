package gitops

import (
	"path/filepath"
	"strings"
	"sync"
)

var repoLocks sync.Map

func lockRepo(path string) func() {
	key := repoLockKey(path)
	value, _ := repoLocks.LoadOrStore(key, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func repoLockKey(path string) string {
	abs, err := filepath.Abs(strings.TrimSpace(path))
	if err != nil {
		abs = strings.TrimSpace(path)
	}
	return strings.ToLower(filepath.Clean(abs))
}
