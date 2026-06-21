// Package watcher provides file system watching with debounce and ignore support.
// The Watch function returns a channel of coalesced change events.
package watcher

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Event represents a file change within the watched directory.
type Event struct {
	Path string // relative path from the watch root
	Op   string // "CREATE", "WRITE", "REMOVE", "RENAME", "CHMOD"
}

// Options control the watcher behavior.
type Options struct {
	Root     string        // directory to watch (default: ".")
	Debounce time.Duration // coalesce rapid changes within this window (default: 500ms)
	Ignore   []string      // glob patterns to skip (e.g. [".git/*", "node_modules/*"])
}

// Watch starts a file watcher on the given directory.
// Events are coalesced within the debounce window and sent to the returned channel.
// The watcher stops when ctx is cancelled (the channel is closed).
func Watch(ctx context.Context, opts Options) (<-chan Event, error) {
	if opts.Root == "" {
		opts.Root = "."
	}
	if opts.Debounce <= 0 {
		opts.Debounce = 500 * time.Millisecond
	}

	absRoot, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	if _, err := os.Stat(absRoot); err != nil {
		return nil, fmt.Errorf("watch root not found: %w", err)
	}

	eventCh := make(chan Event, 10)

	go func() {
		defer close(eventCh)
		w := &pollWatcher{
			root:      absRoot,
			debounce:  opts.Debounce,
			ignore:    opts.Ignore,
			snapshots: make(map[string]os.FileInfo),
		}
		w.loop(ctx, eventCh)
	}()

	return eventCh, nil
}

// pollWatcher uses periodic polling (cross-platform, no CGO dependency).
// For a production watcher, replace with fsnotify. Polling is simpler and
// works on all platforms without native dependencies.
type pollWatcher struct {
	root      string
	debounce  time.Duration
	ignore    []string
	snapshots map[string]os.FileInfo
	mu        sync.Mutex
}

func (w *pollWatcher) loop(ctx context.Context, eventCh chan<- Event) {
	ticker := time.NewTicker(w.debounce / 2) // check twice per debounce window
	defer ticker.Stop()

	var pending []Event
	var debounceTimer *time.Timer

	flush := func() {
		if len(pending) == 0 {
			return
		}
		// Deduplicate: same path 鈫?keep latest
		seen := make(map[string]Event)
		for _, ev := range pending {
			seen[ev.Path] = ev
		}
		for _, ev := range seen {
			select {
			case eventCh <- ev:
			case <-ctx.Done():
				return
			}
		}
		pending = nil
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			changed := w.scan()
			if len(changed) > 0 {
				pending = append(pending, changed...)
				// Reset the debounce timer
				if debounceTimer != nil {
					debounceTimer.Stop()
				}
				debounceTimer = time.AfterFunc(w.debounce, flush)
			}
		}
	}
}

func (w *pollWatcher) scan() []Event {
	w.mu.Lock()
	defer w.mu.Unlock()

	var events []Event
	newSnapshots := make(map[string]os.FileInfo)

	err := filepath.Walk(w.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip inaccessible files
		}

		rel, err := filepath.Rel(w.root, path)
		if err != nil {
			return nil
		}

		// Check ignore patterns
		if w.isIgnored(rel) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		newSnapshots[rel] = info

		prev, exists := w.snapshots[rel]
		if !exists {
			events = append(events, Event{Path: rel, Op: "CREATE"})
		} else if prev.ModTime() != info.ModTime() {
			events = append(events, Event{Path: rel, Op: "WRITE"})
		}
		return nil
	})

	if err != nil {
		log.Printf("[watcher] walk error: %v", err)
	}

	// Detect deletions
	for rel := range w.snapshots {
		if _, exists := newSnapshots[rel]; !exists {
			events = append(events, Event{Path: rel, Op: "REMOVE"})
		}
	}

	w.snapshots = newSnapshots
	return events
}

func (w *pollWatcher) isIgnored(rel string) bool {
	for _, pattern := range w.ignore {
		matched, err := filepath.Match(pattern, rel)
		if err == nil && matched {
			return true
		}
		// Also match prefix (e.g. ".git/*" matches ".git/objects/...")
		if strings.HasSuffix(pattern, "/*") {
			prefix := strings.TrimSuffix(pattern, "/*")
			if strings.HasPrefix(rel, prefix+"/") {
				return true
			}
		}
	}
	return false
}
