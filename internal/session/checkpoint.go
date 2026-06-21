package session

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/workspaceignore"
)

type BackendType string

const (
	BackendSandbox   BackendType = "sandbox"
	BackendGoroutine BackendType = "goroutine"
)

type WorkspaceSnapshot struct {
	ID         string    `json:"id"`
	SourcePath string    `json:"source_path"`
	StoredPath string    `json:"stored_path"`
	Backend    string    `json:"backend,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type MemoryProposalRecord struct {
	ID               string    `json:"id"`
	SourceNode       string    `json:"source_node"`
	SourceCheckpoint string    `json:"source_checkpoint"`
	Kind             string    `json:"kind"`
	ContentSummary   string    `json:"content_summary"`
	WhyReusable      string    `json:"why_reusable"`
	Approved         bool      `json:"approved"`
	MemoryID         string    `json:"memory_id,omitempty"`
	MemoryPath       string    `json:"memory_path,omitempty"`
	RejectedReason   string    `json:"rejected_reason,omitempty"`
	ReviewedAt       time.Time `json:"reviewed_at,omitempty"`
}

type Checkpoint struct {
	ID                   string                       `json:"id"`
	SessionID            string                       `json:"session_id"`
	ParentCheckpointIDs  []string                     `json:"parent_checkpoint_ids,omitempty"`
	WorkspaceSnapshotRef string                       `json:"workspace_snapshot_ref,omitempty"`
	MemoryIDs            []string                     `json:"memory_ids,omitempty"`
	Artifacts            map[string]string            `json:"artifacts,omitempty"`
	ArtifactRefs         map[string]types.ArtifactRef `json:"artifact_refs,omitempty"`
	TaskResults          map[string]string            `json:"task_results,omitempty"`
	Context              map[string]any               `json:"context,omitempty"`
	History              []CheckpointMessage          `json:"history,omitempty"`
	Goal                 string                       `json:"goal"`
	AgentName            string                       `json:"agent_name"`
	Backend              BackendType                  `json:"backend"`
	Degraded             bool                         `json:"degraded,omitempty"`
	FallbackReason       string                       `json:"fallback_reason,omitempty"`
	SourceNodes          []string                     `json:"source_nodes,omitempty"`
	ModelUsed            string                       `json:"model_used,omitempty"`
	TokensUsed           int                          `json:"tokens_used"`
	DurationMillis       int64                        `json:"duration_millis,omitempty"`
	Success              bool                         `json:"success"`
	CreatedAt            time.Time                    `json:"created_at"`
	Tags                 []string                     `json:"tags,omitempty"`
	MemoryProposals      []MemoryProposalRecord       `json:"memory_proposals,omitempty"`
}

type CheckpointMessage struct {
	Role             string `json:"role"`
	Content          string `json:"content"`
	SourceNode       string `json:"source_node,omitempty"`
	SourceCheckpoint string `json:"source_checkpoint,omitempty"`
}

func (s *Store) NewCheckpoint(sessionID string, cp *Checkpoint) (string, error) {
	s.mu.Lock()

	if _, ok := s.nodes[sessionID]; !ok {
		s.mu.Unlock()
		return "", fmt.Errorf("session %s not found", sessionID)
	}
	cpID := s.genID("ckpt")
	cp.ID = cpID
	if cp.CreatedAt.IsZero() {
		cp.CreatedAt = time.Now()
	}
	s.checkpoints[cpID] = cp
	s.nodes[sessionID].CheckpointID = cpID
	s.heads[cp.AgentName] = sessionID
	s.mu.Unlock()
	_ = s.autosave()
	return cpID, nil
}

func (s *Store) GetCheckpoint(checkpointID string) *Checkpoint {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.checkpoints[checkpointID]
}

func (s *Store) SetWorkspaceSnapshot(snapshot *WorkspaceSnapshot) string {
	s.mu.Lock()
	id := s.genID("ws")
	snapshot.ID = id
	if snapshot.CreatedAt.IsZero() {
		snapshot.CreatedAt = time.Now()
	}
	s.workspaceSnapshots[id] = snapshot
	s.mu.Unlock()
	_ = s.autosave()
	return id
}

func (s *Store) GetWorkspaceSnapshot(id string) *WorkspaceSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.workspaceSnapshots[id]
}

func (s *Store) ListCheckpoints() []*Checkpoint {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Checkpoint, 0, len(s.checkpoints))
	for _, cp := range s.checkpoints {
		out = append(out, cp)
	}
	return out
}

func (s *Store) ListPendingMemoryProposals() []MemoryProposalRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []MemoryProposalRecord
	for _, cp := range s.checkpoints {
		for _, proposal := range cp.MemoryProposals {
			if proposal.ReviewedAt.IsZero() {
				out = append(out, proposal)
			}
		}
	}
	return out
}

func (s *Store) ApplyMemoryReviewResults(results []types.MemoryReviewResult) {
	if len(results) == 0 {
		return
	}
	byID := make(map[string]types.MemoryReviewResult, len(results))
	for _, result := range results {
		byID[result.ProposalID] = result
	}

	s.mu.Lock()
	for _, cp := range s.checkpoints {
		for i := range cp.MemoryProposals {
			result, ok := byID[cp.MemoryProposals[i].ID]
			if !ok {
				continue
			}
			cp.MemoryProposals[i].ReviewedAt = time.Now()
			cp.MemoryProposals[i].Approved = result.Approved
			cp.MemoryProposals[i].MemoryID = result.MemoryID
			cp.MemoryProposals[i].MemoryPath = result.MemoryPath
			if !result.Approved {
				cp.MemoryProposals[i].RejectedReason = result.Reason
				continue
			}
			if result.MemoryID != "" && !containsString(cp.MemoryIDs, result.MemoryID) {
				cp.MemoryIDs = append(cp.MemoryIDs, result.MemoryID)
			}
		}
	}
	s.mu.Unlock()
	_ = s.autosave()
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func CopyWorkspace(srcDir, dstDir string) error {
	info, err := os.Stat(srcDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("workspace source is not a directory: %s", srcDir)
	}
	if err := os.RemoveAll(dstDir); err != nil {
		return err
	}
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	return filepath.Walk(srcDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == dstDir || strings.HasPrefix(path, dstDir+string(filepath.Separator)) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if workspaceignore.MatchDefault(rel) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dstDir, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target, info.Mode())
	})
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return os.Chmod(dst, mode)
}
