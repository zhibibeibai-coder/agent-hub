package session

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Current returns the active session ID for an agent.
func (s *Store) Current(agentName string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.heads[agentName]
}

// GetNode returns a session node by ID.
func (s *Store) GetNode(sessionID string) *Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.nodes[sessionID]
}

// GetSmartest returns the highest-scoring local semantic candidate for an agent.
func (s *Store) GetSmartest(agentName string) *Node {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var best *Node
	bestScore := 0
	for _, node := range s.nodes {
		if node.State == nil || node.State.AgentName != agentName {
			continue
		}
		if !node.State.Success {
			continue
		}
		score := s.smartestScoreForNodeLocked(node).Score
		if best == nil || score > bestScore || (score == bestScore && node.State.TokensUsed > best.State.TokensUsed) {
			best = node
			bestScore = score
		}
	}
	return best
}

func (s *Store) GetSmartestCheckpoint(agentName string) *Checkpoint {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var best *Checkpoint
	bestScore := 0
	for _, cp := range s.checkpoints {
		if cp.AgentName != agentName {
			continue
		}
		if !cp.Success {
			continue
		}
		score := s.smartestScoreForCheckpointLocked(cp).Score
		if best == nil || score > bestScore || (score == bestScore && cp.TokensUsed > best.TokensUsed) {
			best = cp
			bestScore = score
		}
	}
	return best
}

func (s *Store) CurrentCheckpoint(agentName string) *Checkpoint {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sessionID := s.heads[agentName]
	if sessionID == "" {
		return nil
	}
	node := s.nodes[sessionID]
	if node == nil || node.CheckpointID == "" {
		return nil
	}
	return s.checkpoints[node.CheckpointID]
}

// ListSnapshots returns all immutable snapshots in creation order.
func (s *Store) ListSnapshots() []*Node {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Node, 0, len(s.snapshots))
	for _, node := range s.nodes {
		if node.HasSnapshot() {
			result = append(result, node)
		}
	}
	return result
}

// TreeString returns an ASCII tree representation for debugging.
func (s *Store) TreeString() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result string
	visited := make(map[string]bool)

	var walk func(nodeID string, prefix string, isLast bool)
	walk = func(nodeID string, prefix string, isLast bool) {
		if visited[nodeID] {
			return
		}
		visited[nodeID] = true

		node := s.nodes[nodeID]
		connector := "|-- "
		if isLast {
			connector = "`-- "
		}

		tagStr := ""
		if len(node.Tags) > 0 {
			tagStr = fmt.Sprintf(" [%v]", node.Tags)
		}
		snapStr := ""
		if node.HasSnapshot() {
			ckpt := ""
			if node.CheckpointID != "" {
				ckpt = fmt.Sprintf(", checkpoint: %s", node.CheckpointID)
			}
			snapStr = fmt.Sprintf(" (snapshot: %dtok, %v%s)", node.State.TokensUsed, node.State.Duration.Round(time.Second), ckpt)
		} else {
			snapStr = " (no snapshot)"
		}
		result += fmt.Sprintf("%s%s%s%s%s\n", prefix, connector, node.ID, tagStr, snapStr)

		childPrefix := prefix
		if isLast {
			childPrefix += "    "
		} else {
			childPrefix += "|   "
		}

		for i, childID := range node.Children {
			walk(childID, childPrefix, i == len(node.Children)-1)
		}
	}

	roots := make([]string, 0)
	for _, node := range s.nodes {
		if node.IsRoot() {
			roots = append(roots, node.ID)
		}
	}

	for i, rootID := range roots {
		walk(rootID, "", i == len(roots)-1)
	}

	return result
}

// HeadString returns current head pointers per agent.
func (s *Store) HeadString() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result string
	for agent, sessionID := range s.heads {
		node := s.nodes[sessionID]
		tag := ""
		if node != nil && len(node.Tags) > 0 {
			tag = fmt.Sprintf(" %v", node.Tags)
		}
		result += fmt.Sprintf("  %s -> %s%s\n", agent, sessionID, tag)
	}
	return result
}

type PersistedState struct {
	Nodes              map[string]*Node              `json:"nodes"`
	Heads              map[string]string             `json:"heads"`
	Snapshots          []string                      `json:"snapshots"`
	Checkpoints        map[string]*Checkpoint        `json:"checkpoints"`
	WorkspaceSnapshots map[string]*WorkspaceSnapshot `json:"workspace_snapshots"`
	TokenFeedback      []TokenFeedback               `json:"token_feedback,omitempty"`
	NextID             int                           `json:"next_id"`
}

// Save writes the session tree to disk.
func (s *Store) Save(path string) error {
	backend, err := NewFileSessionStoreBackend(path)
	if err != nil {
		return err
	}
	return s.saveToBackend(backend)
}

// Load restores the session tree from disk.
func (s *Store) Load(path string) error {
	backend, err := NewFileSessionStoreBackend(path)
	if err != nil {
		return err
	}
	sp, err := backend.Load()
	if err != nil {
		return err
	}
	s.applyPersistedState(*sp)
	return nil
}

func (s *Store) snapshotPersistedState() (PersistedState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return copyPersistedState(PersistedState{
		Nodes:              s.nodes,
		Heads:              s.heads,
		Snapshots:          s.snapshots,
		Checkpoints:        s.checkpoints,
		WorkspaceSnapshots: s.workspaceSnapshots,
		TokenFeedback:      s.tokenFeedback,
		NextID:             s.nextID,
	})
}

func (s *Store) saveToBackend(backend SessionStoreBackend) error {
	if backend == nil {
		return fmt.Errorf("session persistence backend is required")
	}
	s.persistMu.Lock()
	defer s.persistMu.Unlock()

	sp, err := s.snapshotPersistedState()
	if err != nil {
		return fmt.Errorf("snapshot session store: %w", err)
	}
	if err := backend.Save(sp); err != nil {
		return fmt.Errorf("save session store to %s: %w", backend.Description(), err)
	}
	return nil
}

func (s *Store) applyPersistedState(sp PersistedState) {
	normalizePersistedState(&sp)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nodes = sp.Nodes
	s.heads = sp.Heads
	s.snapshots = sp.Snapshots
	s.checkpoints = sp.Checkpoints
	s.workspaceSnapshots = sp.WorkspaceSnapshots
	s.tokenFeedback = sp.TokenFeedback
	s.nextID = sp.NextID
}

func normalizePersistedState(sp *PersistedState) {
	if sp.Nodes == nil {
		sp.Nodes = make(map[string]*Node)
	}
	if sp.Heads == nil {
		sp.Heads = make(map[string]string)
	}
	if sp.Snapshots == nil {
		sp.Snapshots = make([]string, 0)
	}
	if sp.Checkpoints == nil {
		sp.Checkpoints = make(map[string]*Checkpoint)
	}
	if sp.WorkspaceSnapshots == nil {
		sp.WorkspaceSnapshots = make(map[string]*WorkspaceSnapshot)
	}
	if sp.TokenFeedback == nil {
		sp.TokenFeedback = make([]TokenFeedback, 0)
	}
	nextID := sp.NextID
	for id := range sp.Nodes {
		nextID = maxIDSuffix(nextID, id)
	}
	for _, id := range sp.Snapshots {
		nextID = maxIDSuffix(nextID, id)
	}
	for id := range sp.Checkpoints {
		nextID = maxIDSuffix(nextID, id)
	}
	for id := range sp.WorkspaceSnapshots {
		nextID = maxIDSuffix(nextID, id)
	}
	sp.NextID = nextID
}

func maxIDSuffix(current int, id string) int {
	idx := strings.LastIndex(id, "-")
	if idx < 0 || idx == len(id)-1 {
		return current
	}
	n, err := strconv.Atoi(id[idx+1:])
	if err != nil || n <= current {
		return current
	}
	return n
}

// ForEachNode iterates over all nodes.
func (s *Store) ForEachNode(fn func(*Node)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, n := range s.nodes {
		fn(n)
	}
}

// CloneSession clones a session by ID and returns the new session ID.
func (s *Store) CloneSession(sourceID, newGoal string) (string, error) {
	s.mu.RLock()
	source, ok := s.nodes[sourceID]
	if !ok {
		s.mu.RUnlock()
		return "", fmt.Errorf("source session %s not found", sourceID)
	}
	agentName := "cloned"
	if source.State != nil {
		agentName = source.State.AgentName
	}
	s.mu.RUnlock()

	return s.Clone(sourceID, agentName, newGoal)
}
