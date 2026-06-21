package session

func (s *Store) sessionMemoryIDsLocked(node *Node) []string {
	if node == nil || node.State == nil {
		return nil
	}
	seen := make(map[string]bool)
	out := appendUniqueMemoryIDs(nil, seen, node.State.MemoryIDs)
	if node.CheckpointID == "" {
		return out
	}
	if checkpoint := s.checkpoints[node.CheckpointID]; checkpoint != nil {
		out = appendUniqueMemoryIDs(out, seen, checkpoint.MemoryIDs)
	}
	return out
}

func appendUniqueMemoryIDs(dst []string, seen map[string]bool, ids []string) []string {
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		dst = append(dst, id)
	}
	return dst
}
