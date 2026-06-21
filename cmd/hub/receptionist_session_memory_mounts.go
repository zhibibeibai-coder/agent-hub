package main

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func sessionMemoryMountParts(store *session.Store, checkpointID string) []string {
	return sessionMemoryMountPartsWithState(store, checkpointID, nil)
}

func sessionMemoryMountPartsWithState(store *session.Store, checkpointID string, state *session.State) []string {
	var rawIDs []string
	if state != nil {
		rawIDs = append(rawIDs, state.MemoryIDs...)
	}
	if store == nil || strings.TrimSpace(checkpointID) == "" {
		return memoryMountPartsFromIDs(rawIDs)
	}
	if checkpoint := store.GetCheckpoint(checkpointID); checkpoint != nil {
		rawIDs = append(rawIDs, checkpoint.MemoryIDs...)
	}
	return memoryMountPartsFromIDs(rawIDs)
}

func memoryMountPartsFromIDs(rawIDs []string) []string {
	ids := compactMemoryIDs(rawIDs)
	if len(ids) == 0 {
		return nil
	}
	return []string{
		fmt.Sprintf("memory_mounts=%d", len(ids)),
		"memory_ids=" + joinedOrNone(ids),
	}
}

func compactMemoryIDs(ids []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, id := range ids {
		id = strings.ReplaceAll(strings.TrimSpace(id), "|", "/")
		id = strings.Join(strings.Fields(id), " ")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
