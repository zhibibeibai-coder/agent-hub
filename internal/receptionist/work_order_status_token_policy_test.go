package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesTokenPolicyObservation(t *testing.T) {
	tokenPolicy := &WorkOrderTokenPolicy{
		Decisions:              3,
		ModelOverrides:         2,
		CheckpointPreferences:  1,
		SemanticReviewRetries:  1,
		ReplacementSuggestions: 1,
		UserFeedbackEvidence:   2,
		DetailsRedacted:        true,
		Scope:                  "local_partial",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		TokenPolicy: tokenPolicy,
	})
	tokenPolicy.Decisions = 99
	tokenPolicy.Scope = "complete_token_efficiency_engine=true"

	if status.TokenPolicy == nil || status.TokenPolicy.Decisions != 3 ||
		status.TokenPolicy.ModelOverrides != 2 ||
		status.TokenPolicy.CheckpointPreferences != 1 ||
		status.TokenPolicy.SemanticReviewRetries != 1 ||
		status.TokenPolicy.ReplacementSuggestions != 1 ||
		status.TokenPolicy.UserFeedbackEvidence != 2 ||
		!status.TokenPolicy.DetailsRedacted ||
		status.TokenPolicy.Scope != "local_partial" {
		t.Fatalf("expected cloned token policy summary, got %#v", status.TokenPolicy)
	}
}
