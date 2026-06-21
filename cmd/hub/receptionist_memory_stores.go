package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func (s *receptionistShell) renderMemoryStores() string {
	if s.hub == nil || s.hub.MemoryManager() == nil {
		return "Memory manager is not available for this receptionist.\n"
	}
	stores := s.hub.MemoryManager().ListStores()
	mounts := s.memoryStoreMounts()
	missing := unconfiguredMemoryMountIDs(stores, mounts)
	if len(stores) == 0 {
		var b strings.Builder
		b.WriteString("No durable memory stores are configured yet.\n")
		b.WriteString(renderUnconfiguredMemoryRefsLine(missing))
		return b.String()
	}
	sort.SliceStable(stores, func(i, j int) bool {
		return stores[i].Name < stores[j].Name
	})

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Durable memory stores (%d)\n", len(stores)))
	for _, store := range stores {
		b.WriteString(renderMemoryStoreLine(store, mounts[store.ID]))
	}
	b.WriteString(renderUnconfiguredMemoryRefsLine(missing))
	return b.String()
}

func renderMemoryStoreLine(store *session.MemoryStore, mount memoryStoreMountSummary) string {
	stats := store.Stats()
	parts := []string{
		"id=" + blankAs(store.ID, "(missing)"),
		"name=" + blankAs(store.Name, "(unnamed)"),
		fmt.Sprintf("memory_count=%v", stats["memory_count"]),
		fmt.Sprintf("total_size_kb=%v", stats["total_size_kb"]),
		fmt.Sprintf("mounted_checkpoints=%d", len(mount.checkpoints)),
		fmt.Sprintf("mounted_sessions=%d", len(mount.sessions)),
	}
	if len(mount.agents) > 0 {
		parts = append(parts, "agents="+joinedOrNone(sortedMemoryMountKeys(mount.agents)))
	}
	if store.Description != "" {
		parts = append(parts, "description="+compactSessionGoal(store.Description))
	}
	return strings.Join(parts, " | ") + "\n"
}

type memoryStoreMountSummary struct {
	checkpoints map[string]bool
	sessions    map[string]bool
	agents      map[string]bool
}

func (s *receptionistShell) memoryStoreMounts() map[string]memoryStoreMountSummary {
	mounts := make(map[string]memoryStoreMountSummary)
	if s.hub == nil || s.hub.SessionStore() == nil {
		return mounts
	}
	s.hub.SessionStore().ForEachNode(func(node *session.Node) {
		if node == nil || node.State == nil {
			return
		}
		for _, memoryID := range node.State.MemoryIDs {
			memoryID = strings.TrimSpace(memoryID)
			if memoryID == "" {
				continue
			}
			mount := mounts[memoryID]
			mount = addMemoryStateMount(mount, node)
			mounts[memoryID] = mount
		}
	})
	for _, checkpoint := range s.hub.SessionStore().ListCheckpoints() {
		if checkpoint == nil {
			continue
		}
		for _, memoryID := range checkpoint.MemoryIDs {
			memoryID = strings.TrimSpace(memoryID)
			if memoryID == "" {
				continue
			}
			mount := mounts[memoryID]
			mount = addMemoryMount(mount, checkpoint)
			mounts[memoryID] = mount
		}
	}
	return mounts
}

func addMemoryStateMount(mount memoryStoreMountSummary, node *session.Node) memoryStoreMountSummary {
	mount = ensureMemoryMountMaps(mount)
	if node.ID != "" {
		mount.sessions[node.ID] = true
	}
	if node.State != nil && node.State.AgentName != "" {
		mount.agents[node.State.AgentName] = true
	}
	return mount
}

func addMemoryMount(mount memoryStoreMountSummary, checkpoint *session.Checkpoint) memoryStoreMountSummary {
	mount = ensureMemoryMountMaps(mount)
	if checkpoint.ID != "" {
		mount.checkpoints[checkpoint.ID] = true
	}
	if checkpoint.SessionID != "" {
		mount.sessions[checkpoint.SessionID] = true
	}
	if checkpoint.AgentName != "" {
		mount.agents[checkpoint.AgentName] = true
	}
	return mount
}

func ensureMemoryMountMaps(mount memoryStoreMountSummary) memoryStoreMountSummary {
	if mount.checkpoints == nil {
		mount.checkpoints = make(map[string]bool)
		mount.sessions = make(map[string]bool)
		mount.agents = make(map[string]bool)
	}
	return mount
}

func sortedMemoryMountKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func unconfiguredMemoryMountIDs(stores []*session.MemoryStore, mounts map[string]memoryStoreMountSummary) []string {
	known := make(map[string]bool, len(stores))
	for _, store := range stores {
		if store == nil {
			continue
		}
		id := strings.TrimSpace(store.ID)
		if id != "" {
			known[id] = true
		}
	}
	var missing []string
	for id := range mounts {
		id = strings.TrimSpace(id)
		if id != "" && !known[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	return compactMemoryIDs(missing)
}

func renderUnconfiguredMemoryRefsLine(missing []string) string {
	if len(missing) == 0 {
		return ""
	}
	return fmt.Sprintf("unconfigured_memory_refs=%d | memory_ids=%s\n", len(missing), joinedOrNone(missing))
}
