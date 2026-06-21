package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerLaunchStatusStore struct {
	path  string
	mu    sync.Mutex
	clock func() time.Time
}

type workerLaunchStatusFile struct {
	Processed map[string]time.Time               `json:"processed,omitempty"`
	Requests  map[string]WorkerLaunchStatusEntry `json:"requests,omitempty"`
}

type WorkerLaunchStatusEntry struct {
	ID                string            `json:"id"`
	State             string            `json:"state"`
	WorkerName        string            `json:"worker_name,omitempty"`
	Backend           types.BackendType `json:"backend,omitempty"`
	AgentRole         string            `json:"agent_role,omitempty"`
	Harness           string            `json:"harness,omitempty"`
	CapabilityProfile string            `json:"capability_profile,omitempty"`
	ModelOverride     string            `json:"model_override,omitempty"`
	SessionID         string            `json:"session_id,omitempty"`
	InputCheckpointID string            `json:"input_checkpoint_id,omitempty"`
	SandboxTemplate   string            `json:"sandbox_template,omitempty"`
	SkillCount        int               `json:"skill_count,omitempty"`
	MCPServerCount    int               `json:"mcp_server_count,omitempty"`
	Attempts          int               `json:"attempts,omitempty"`
	LastError         string            `json:"last_error,omitempty"`
	CreatedAt         time.Time         `json:"created_at,omitempty"`
	UpdatedAt         time.Time         `json:"updated_at,omitempty"`
	LaunchedAt        *time.Time        `json:"launched_at,omitempty"`
	AdmittedAt        *time.Time        `json:"admitted_at,omitempty"`
	RetiringAt        *time.Time        `json:"retiring_at,omitempty"`
	RetiredAt         *time.Time        `json:"retired_at,omitempty"`
}

func NewWorkerLaunchStatusStore(path string) *WorkerLaunchStatusStore {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	return &WorkerLaunchStatusStore{path: path, clock: time.Now}
}

func (s *WorkerLaunchStatusStore) WithClock(clock func() time.Time) *WorkerLaunchStatusStore {
	if s == nil {
		return nil
	}
	clone := *s
	clone.mu = sync.Mutex{}
	if clock != nil {
		clone.clock = clock
	}
	return &clone
}

func (s *WorkerLaunchStatusStore) Load(ctx context.Context) (map[string]struct{}, error) {
	out := map[string]struct{}{}
	if s == nil {
		return out, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDocLocked(ctx)
	if err != nil {
		return nil, err
	}
	for id := range doc.Processed {
		if strings.TrimSpace(id) != "" {
			out[id] = struct{}{}
		}
	}
	return out, nil
}

func (s *WorkerLaunchStatusStore) LoadEntries(ctx context.Context) (map[string]WorkerLaunchStatusEntry, error) {
	out := map[string]WorkerLaunchStatusEntry{}
	if s == nil {
		return out, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDocLocked(ctx)
	if err != nil {
		return nil, err
	}
	for id, entry := range doc.Requests {
		if strings.TrimSpace(id) == "" {
			continue
		}
		out[id] = entry
	}
	return out, nil
}

func (s *WorkerLaunchStatusStore) MarkProcessed(ctx context.Context, id string) error {
	if s == nil || strings.TrimSpace(id) == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDocLocked(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	if doc.Processed == nil {
		doc.Processed = map[string]time.Time{}
	}
	doc.Processed[id] = now
	if doc.Requests == nil {
		doc.Requests = map[string]WorkerLaunchStatusEntry{}
	}
	entry := doc.Requests[id]
	if entry.ID == "" {
		entry.ID = id
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = now
	}
	if entry.State == "" || entry.State == "launching" {
		entry.State = "launched"
	}
	if entry.State == "launched" && entry.LaunchedAt == nil {
		entry.LaunchedAt = timePtr(now)
	}
	entry.UpdatedAt = now
	doc.Requests[id] = entry
	return s.writeDocLocked(ctx, doc)
}

func (s *WorkerLaunchStatusStore) updateEntry(ctx context.Context, id string, update func(WorkerLaunchStatusEntry, time.Time) WorkerLaunchStatusEntry) error {
	if s == nil || strings.TrimSpace(id) == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDocLocked(ctx)
	if err != nil {
		return err
	}
	if doc.Requests == nil {
		doc.Requests = map[string]WorkerLaunchStatusEntry{}
	}
	now := s.now()
	entry := update(doc.Requests[id], now)
	if strings.TrimSpace(entry.ID) == "" {
		entry.ID = id
	}
	doc.Requests[id] = entry
	return s.writeDocLocked(ctx, doc)
}

func (s *WorkerLaunchStatusStore) loadDocLocked(ctx context.Context) (workerLaunchStatusFile, error) {
	if err := ctx.Err(); err != nil {
		return workerLaunchStatusFile{}, err
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return workerLaunchStatusFile{Processed: map[string]time.Time{}, Requests: map[string]WorkerLaunchStatusEntry{}}, nil
		}
		return workerLaunchStatusFile{}, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return workerLaunchStatusFile{Processed: map[string]time.Time{}, Requests: map[string]WorkerLaunchStatusEntry{}}, nil
	}
	var doc workerLaunchStatusFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return workerLaunchStatusFile{}, fmt.Errorf("parse worker launch status: %w", err)
	}
	if doc.Processed == nil {
		doc.Processed = map[string]time.Time{}
	}
	if doc.Requests == nil {
		doc.Requests = map[string]WorkerLaunchStatusEntry{}
	}
	return doc, nil
}

func (s *WorkerLaunchStatusStore) writeDocLocked(ctx context.Context, doc workerLaunchStatusFile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *WorkerLaunchStatusStore) now() time.Time {
	if s.clock == nil {
		return time.Now().UTC()
	}
	return s.clock().UTC()
}

func timePtr(t time.Time) *time.Time {
	t = t.UTC()
	return &t
}
