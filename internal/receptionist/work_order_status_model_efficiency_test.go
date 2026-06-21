package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesModelEfficiencyObservation(t *testing.T) {
	modelEfficiency := &WorkOrderModelEfficiency{
		Profiles:              3,
		TokenTrackedModels:    2,
		LowestAvgTokens:       7,
		SuccessTrackedModels:  2,
		HighestSuccessRatePct: 100,
		ModelNamesRedacted:    true,
		Scope:                 "local_ledger_proxy",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		ModelEfficiency: modelEfficiency,
	})
	modelEfficiency.Profiles = 99
	modelEfficiency.Scope = "semantic_best_model=true"

	if status.ModelEfficiency == nil || status.ModelEfficiency.Profiles != 3 ||
		status.ModelEfficiency.TokenTrackedModels != 2 ||
		status.ModelEfficiency.LowestAvgTokens != 7 ||
		status.ModelEfficiency.SuccessTrackedModels != 2 ||
		status.ModelEfficiency.HighestSuccessRatePct != 100 ||
		!status.ModelEfficiency.ModelNamesRedacted ||
		status.ModelEfficiency.Scope != "local_ledger_proxy" {
		t.Fatalf("expected cloned model efficiency summary, got %#v", status.ModelEfficiency)
	}
}
