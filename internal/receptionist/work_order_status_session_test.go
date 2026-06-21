package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesSessionStoreObservation(t *testing.T) {
	sessionStore := &WorkOrderSessionStore{
		Sessions:                    4,
		AgentsWithSessions:          2,
		OverTargetAgents:            1,
		SessionTargetPerAgent:       10,
		SessionSnapshots:            3,
		ExecutionCheckpoints:        1,
		SessionHeads:                2,
		HighestTokenCandidates:      2,
		HeadOnHighestToken:          1,
		HeadDriftedFromHighestToken: 1,
		MissingHeadState:            0,
		Scope:                       "local_semantic_scorer_v1",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		SessionStore: sessionStore,
	})
	sessionStore.Sessions = 99
	sessionStore.Scope = "semantic_smartest=true"

	if status.SessionStore == nil || status.SessionStore.Sessions != 4 ||
		status.SessionStore.AgentsWithSessions != 2 ||
		status.SessionStore.OverTargetAgents != 1 ||
		status.SessionStore.SessionTargetPerAgent != 10 ||
		status.SessionStore.SessionSnapshots != 3 ||
		status.SessionStore.ExecutionCheckpoints != 1 ||
		status.SessionStore.SessionHeads != 2 ||
		status.SessionStore.HighestTokenCandidates != 2 ||
		status.SessionStore.HeadOnHighestToken != 1 ||
		status.SessionStore.HeadDriftedFromHighestToken != 1 ||
		status.SessionStore.MissingHeadState != 0 ||
		status.SessionStore.Scope != "local_semantic_scorer_v1" {
		t.Fatalf("expected cloned session store summary, got %#v", status.SessionStore)
	}
}
