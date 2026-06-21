package receptionist

type WorkOrderSessionStore struct {
	Sessions                    int    `json:"sessions"`
	AgentsWithSessions          int    `json:"agents_with_sessions"`
	OverTargetAgents            int    `json:"over_target_agents"`
	SessionTargetPerAgent       int    `json:"session_target_per_agent"`
	SessionSnapshots            int    `json:"session_snapshots"`
	ExecutionCheckpoints        int    `json:"execution_checkpoints"`
	SessionHeads                int    `json:"session_heads"`
	HighestTokenCandidates      int    `json:"highest_token_candidates"`
	HeadOnHighestToken          int    `json:"head_on_highest_token"`
	HeadDriftedFromHighestToken int    `json:"head_drifted_from_highest_token"`
	MissingHeadState            int    `json:"missing_head_state"`
	Scope                       string `json:"scope"`
}

func cloneWorkOrderSessionStore(sessionStore *WorkOrderSessionStore) *WorkOrderSessionStore {
	if sessionStore == nil {
		return nil
	}
	cloned := *sessionStore
	return &cloned
}
