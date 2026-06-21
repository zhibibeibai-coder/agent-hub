package main

import (
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func workOrderSessionStoreStatus(hub *orchestrator.Hub) *receptionistpolicy.WorkOrderSessionStore {
	if hub == nil || hub.SessionStore() == nil {
		return nil
	}
	store := hub.SessionStore()
	sessions := collectSwarmSessionStats(store)
	heads := summarizeSwarmSessionHeads(store)
	return &receptionistpolicy.WorkOrderSessionStore{
		Sessions:                    sessions.sessions,
		AgentsWithSessions:          sessions.agents,
		OverTargetAgents:            sessions.overTarget,
		SessionTargetPerAgent:       targetAgentSessionLimit,
		SessionSnapshots:            len(store.ListSnapshots()),
		ExecutionCheckpoints:        len(store.ListCheckpoints()),
		SessionHeads:                heads.candidates,
		HighestTokenCandidates:      heads.candidates,
		HeadOnHighestToken:          heads.headOnCandidate,
		HeadDriftedFromHighestToken: heads.headDrifted,
		MissingHeadState:            heads.missingHeadState,
		Scope:                       session.SmartestSelectionScope,
	}
}

func workOrderMemoryMountStatus(hub *orchestrator.Hub) *receptionistpolicy.WorkOrderMemoryMounts {
	if hub == nil {
		return nil
	}
	var storeCount int
	var stores []*session.MemoryStore
	if hub.MemoryManager() != nil {
		stores = hub.MemoryManager().ListStores()
		storeCount = len(stores)
	}
	shell := &receptionistShell{hub: hub}
	mountRefs := shell.memoryStoreMounts()
	mounts := summarizeSwarmMemoryMounts(mountRefs)
	return &receptionistpolicy.WorkOrderMemoryMounts{
		Stores:             storeCount,
		MountedCheckpoints: mounts.checkpoints,
		MountedSessions:    mounts.sessions,
		MountedAgents:      mounts.agents,
		UnconfiguredRefs:   len(unconfiguredMemoryMountIDs(stores, mountRefs)),
		VaultRefsRedacted:  true,
	}
}
