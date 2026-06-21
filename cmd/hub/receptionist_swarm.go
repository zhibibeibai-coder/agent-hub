package main

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func (s *receptionistShell) renderSwarm() string {
	var b strings.Builder
	b.WriteString("Agent Hub swarm overview\n")
	b.WriteString("scope=local_control_plane | live_cubesandbox_two_worker_proven=false | production_fleet=false\n")
	b.WriteString(s.renderSwarmAgentsLine())
	b.WriteString(s.renderSwarmAgentCapabilitiesLine())
	b.WriteString(s.renderSwarmTasksLine())
	b.WriteString(s.renderSwarmDaemonLine())
	b.WriteString(s.renderSwarmDispatchCapacityLine())
	b.WriteString(s.renderSwarmDAGPlansLine())
	b.WriteString(s.renderSwarmDAGNodesLine())
	b.WriteString(s.renderSwarmDAGMetricsLine())
	b.WriteString(s.renderSwarmModelEfficiencyLine())
	b.WriteString(s.renderSwarmPipelinesLine())
	b.WriteString(s.renderSwarmSessionsLine())
	b.WriteString(s.renderSwarmSessionHeadsLine())
	b.WriteString(s.renderSwarmStoresLine())
	b.WriteString(s.renderSwarmTokenPolicyLine())
	b.WriteString(s.renderSwarmLaunchesLine())
	b.WriteString(s.renderSwarmWorkersLine())
	b.WriteString("detail_commands=/agents,/skills,/agent-sessions <agent>,/task-sessions <id>,/memory-stores,/environments,/vaults,/pipelines\n")
	return b.String()
}

func (s *receptionistShell) renderSwarmAgentsLine() string {
	if s.hub == nil {
		return "agents=unavailable\n"
	}
	status := "ok"
	if err := s.hub.RosterValidationError(); err != nil {
		status = "invalid"
	}
	return fmt.Sprintf("agents=%d | max_roster=20 | roster_contract=%s\n", len(s.hub.Roster()), status)
}

func (s *receptionistShell) renderSwarmPipelinesLine() string {
	entries, err := loadPipelineCatalog(resolvePipelineCatalogRoot())
	if err != nil {
		return "pipeline_templates=unavailable\n"
	}
	stats := summarizePipelineCatalog(entries)
	return fmt.Sprintf("pipeline_templates=%d | dag_templates=%d | stage_pipelines=%d\n", stats.templates, stats.dags, stats.stages)
}

func (s *receptionistShell) renderSwarmSessionsLine() string {
	if s.hub == nil || s.hub.SessionStore() == nil {
		return "sessions=unavailable\n"
	}
	stats := collectSwarmSessionStats(s.hub.SessionStore())
	return fmt.Sprintf(
		"sessions=%d | agents_with_sessions=%d | over_target_agents=%d | session_target_per_agent=%d | session_snapshots=%d | execution_checkpoints=%d\n",
		stats.sessions,
		stats.agents,
		stats.overTarget,
		targetAgentSessionLimit,
		len(s.hub.SessionStore().ListSnapshots()),
		len(s.hub.SessionStore().ListCheckpoints()),
	)
}

func (s *receptionistShell) renderSwarmStoresLine() string {
	var stores []*session.MemoryStore
	if s.hub != nil && s.hub.MemoryManager() != nil {
		stores = s.hub.MemoryManager().ListStores()
	}
	mountRefs := s.memoryStoreMounts()
	mounts := summarizeSwarmMemoryMounts(mountRefs)
	return fmt.Sprintf(
		"memory_stores=%d | memory_mounted_checkpoints=%d | memory_mounted_sessions=%d | memory_mounted_agents=%d | unconfigured_memory_refs=%d | vault_refs=redacted\n",
		len(stores),
		mounts.checkpoints,
		mounts.sessions,
		mounts.agents,
		len(unconfiguredMemoryMountIDs(stores, mountRefs)),
	)
}

func (s *receptionistShell) renderSwarmWorkersLine() string {
	if s.pool == nil {
		return "workers=unavailable\n"
	}
	snapshot := s.pool.FleetSnapshot()
	return fmt.Sprintf(
		"workers=%d | pool_size=%d | active=%d | queue_depth=%d | total_dispatched=%d\n",
		len(snapshot.Workers),
		snapshot.PoolSize,
		snapshot.Active,
		snapshot.QueueDepth,
		snapshot.TotalDispatched,
	)
}

type swarmSessionStats struct {
	sessions   int
	agents     int
	overTarget int
}

type swarmMemoryMountStats struct {
	checkpoints int
	sessions    int
	agents      int
}

type pipelineCatalogStats struct {
	templates  int
	dags       int
	stages     int
	unreadable int
}

func summarizePipelineCatalog(entries []pipelineCatalogEntry) pipelineCatalogStats {
	stats := pipelineCatalogStats{templates: len(entries)}
	for _, entry := range entries {
		switch entry.Kind {
		case "dag":
			stats.dags++
		case "stage_pipeline":
			stats.stages++
		case "unreadable":
			stats.unreadable++
		}
	}
	return stats
}

func collectSwarmSessionStats(store *session.Store) swarmSessionStats {
	counts := make(map[string]int)
	store.ForEachNode(func(node *session.Node) {
		if node == nil || node.State == nil || node.State.AgentName == "" {
			return
		}
		counts[node.State.AgentName]++
	})
	stats := swarmSessionStats{agents: len(counts)}
	for _, count := range counts {
		stats.sessions += count
		if count > targetAgentSessionLimit {
			stats.overTarget++
		}
	}
	return stats
}

func summarizeSwarmMemoryMounts(mounts map[string]memoryStoreMountSummary) swarmMemoryMountStats {
	stats := swarmMemoryMountStats{}
	agents := make(map[string]bool)
	for _, mount := range mounts {
		stats.checkpoints += len(mount.checkpoints)
		stats.sessions += len(mount.sessions)
		for agent := range mount.agents {
			agents[agent] = true
		}
	}
	stats.agents = len(agents)
	return stats
}
