// Package session implements the Session memory tree.
package session

import (
	"fmt"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// State is an immutable snapshot of agent context at a point in time.
// Once captured via Snapshot(), this struct is never modified.
type State struct {
	AgentName   string            `json:"agent_name"`
	Goal        string            `json:"goal"`
	Context     map[string]any    `json:"context"`
	History     []types.Message   `json:"history"`
	TaskResults map[string]string `json:"task_results"`
	MemoryIDs   []string          `json:"memory_ids"`

	TokensUsed int           `json:"tokens_used"`
	ModelUsed  string        `json:"model_used"`
	Duration   time.Duration `json:"duration"`
	Success    bool          `json:"success"`
}

// Node is a vertex in the session tree.
type Node struct {
	ID           string    `json:"id"`
	ParentID     string    `json:"parent_id,omitempty"`
	Children     []string  `json:"children"`
	AgentName    string    `json:"agent_name,omitempty"`
	Goal         string    `json:"goal,omitempty"`
	State        *State    `json:"state"`
	CheckpointID string    `json:"checkpoint_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	Tags         []string  `json:"tags,omitempty"`
}

// IsRoot returns true if this node has no parent.
func (n *Node) IsRoot() bool { return n.ParentID == "" }

// HasSnapshot returns true if state has been captured.
func (n *Node) HasSnapshot() bool { return n.State != nil }

// Store manages the session tree.
//
// Thread-safe. All mutations acquire write lock.
type Store struct {
	nodes              map[string]*Node
	heads              map[string]string
	snapshots          []string
	checkpoints        map[string]*Checkpoint
	workspaceSnapshots map[string]*WorkspaceSnapshot
	tokenFeedback      []TokenFeedback
	persistBackend     SessionStoreBackend
	persistErr         error
	persistMu          sync.Mutex
	mu                 sync.RWMutex
	nextID             int
}

// NewStore creates an empty session store.
func NewStore() *Store {
	return &Store{
		nodes:              make(map[string]*Node),
		heads:              make(map[string]string),
		snapshots:          make([]string, 0),
		checkpoints:        make(map[string]*Checkpoint),
		workspaceSnapshots: make(map[string]*WorkspaceSnapshot),
		tokenFeedback:      make([]TokenFeedback, 0),
	}
}

// NewSession creates a root session (no parent) for an agent.
func (s *Store) NewSession(agentName, goal string) string {
	s.mu.Lock()
	id := s.genID("session")
	node := &Node{
		ID:        id,
		Children:  make([]string, 0),
		CreatedAt: time.Now(),
		AgentName: agentName,
		Goal:      goal,
	}
	s.nodes[id] = node
	s.heads[agentName] = id
	s.mu.Unlock()
	_ = s.autosave()
	return id
}

// Record captures execution results into the session's mutable workspace.
func (s *Store) Record(sessionID string, history []types.Message, taskResults map[string]string, metrics SessionMetrics) error {
	s.mu.Lock()

	node, ok := s.nodes[sessionID]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("session %s not found", sessionID)
	}

	agentName := node.AgentName
	goal := node.Goal
	if node.State != nil {
		if node.State.AgentName != "" {
			agentName = node.State.AgentName
		}
		if node.State.Goal != "" {
			goal = node.State.Goal
		}
	}
	node.State = &State{
		AgentName:   agentName,
		Goal:        goal,
		History:     cloneMessages(history),
		TaskResults: copyMap(taskResults),
		TokensUsed:  metrics.Tokens,
		ModelUsed:   metrics.Model,
		Duration:    metrics.Duration,
		Success:     metrics.Success,
	}
	s.mu.Unlock()
	_ = s.autosave()
	return nil
}

// Snapshot freezes the current session state as an immutable checkpoint.
func (s *Store) Snapshot(sessionID string, tag ...string) (string, error) {
	s.mu.Lock()

	node, ok := s.nodes[sessionID]
	if !ok {
		s.mu.Unlock()
		return "", fmt.Errorf("session %s not found", sessionID)
	}
	if node.State == nil {
		s.mu.Unlock()
		return "", fmt.Errorf("session %s has no state to snapshot - call Record() first", sessionID)
	}

	for _, t := range tag {
		node.Tags = append(node.Tags, t)
	}

	snapID := s.genID("snap")
	s.snapshots = append(s.snapshots, snapID)
	node.CheckpointID = snapID
	s.mu.Unlock()
	_ = s.autosave()
	return snapID, nil
}

// Fork creates a child session branching from a parent session.
func (s *Store) Fork(parentSessionID, agentName, newGoal string) (string, error) {
	s.mu.Lock()

	parent, ok := s.nodes[parentSessionID]
	if !ok {
		s.mu.Unlock()
		return "", fmt.Errorf("parent session %s not found", parentSessionID)
	}
	if parent.State == nil {
		s.mu.Unlock()
		return "", fmt.Errorf("parent session %s has no snapshot - Snapshot() it first", parentSessionID)
	}

	childID := s.genID("session")
	child := &Node{
		ID:        childID,
		ParentID:  parentSessionID,
		Children:  make([]string, 0),
		CreatedAt: time.Now(),
		AgentName: agentName,
		Goal:      newGoal,
		State: &State{
			AgentName:   agentName,
			Goal:        newGoal,
			Context:     copyMapAny(parent.State.Context),
			History:     cloneMessages(parent.State.History),
			TaskResults: copyMap(parent.State.TaskResults),
			MemoryIDs:   s.sessionMemoryIDsLocked(parent),
		},
	}
	s.nodes[childID] = child
	parent.Children = append(parent.Children, childID)
	s.heads[agentName] = childID
	s.mu.Unlock()
	_ = s.autosave()
	return childID, nil
}

// Rollback moves the agent's head pointer back to a previous session.
func (s *Store) Rollback(agentName, targetSessionID string) error {
	s.mu.Lock()

	target, ok := s.nodes[targetSessionID]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("target session %s not found", targetSessionID)
	}
	if target.State == nil {
		s.mu.Unlock()
		return fmt.Errorf("target session %s has no snapshot to rollback to", targetSessionID)
	}

	s.heads[agentName] = targetSessionID
	s.mu.Unlock()
	_ = s.autosave()
	return nil
}

// Clone creates an independent copy of a session's state as a new root session.
func (s *Store) Clone(sourceSessionID, agentName, newGoal string) (string, error) {
	s.mu.Lock()

	source, ok := s.nodes[sourceSessionID]
	if !ok {
		s.mu.Unlock()
		return "", fmt.Errorf("source session %s not found", sourceSessionID)
	}
	if source.State == nil {
		s.mu.Unlock()
		return "", fmt.Errorf("source session %s has no snapshot - Snapshot() it first", sourceSessionID)
	}

	cloneID := s.genID("session")
	clone := &Node{
		ID:        cloneID,
		Children:  make([]string, 0),
		CreatedAt: time.Now(),
		Tags:      []string{"cloned"},
		AgentName: agentName,
		Goal:      newGoal,
		State: &State{
			AgentName:   agentName,
			Goal:        newGoal,
			Context:     copyMapAny(source.State.Context),
			History:     cloneMessages(source.State.History),
			TaskResults: copyMap(source.State.TaskResults),
			MemoryIDs:   s.sessionMemoryIDsLocked(source),
		},
	}
	s.nodes[cloneID] = clone
	s.heads[agentName] = cloneID
	s.mu.Unlock()
	_ = s.autosave()
	return cloneID, nil
}

func (s *Store) genID(prefix string) string {
	s.nextID++
	return fmt.Sprintf("%s-%03d", prefix, s.nextID)
}

// SessionMetrics captures execution statistics for snapshot tagging.
type SessionMetrics struct {
	Tokens   int
	Model    string
	Duration time.Duration
	Success  bool
}

func cloneMessages(src []types.Message) []types.Message {
	dst := make([]types.Message, len(src))
	copy(dst, src)
	return dst
}

func copyMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func copyMapAny(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func copySlice(src []string) []string {
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}
