package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesEnvironmentRefsObservation(t *testing.T) {
	environmentRefs := &WorkOrderEnvironmentRefs{
		PoolAvailable:         true,
		PoolSize:              2,
		RegisteredWorkers:     2,
		SandboxWorkers:        1,
		GoroutineWorkers:      1,
		BackendCapableWorkers: 2,
		LaunchRecords:         2,
		ModelBound:            1,
		SessionBound:          1,
		CheckpointBound:       1,
		SandboxTemplateBound:  1,
		SkillBound:            1,
		MCPBound:              1,
		FormalHarnesses:       1,
		MissingHarnesses:      1,
		Redacted:              true,
		Scope:                 "local_environment_boundary",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		EnvironmentRefs: environmentRefs,
	})
	environmentRefs.PoolSize = 99
	environmentRefs.Scope = "live production fleet proven"

	if status.EnvironmentRefs == nil || status.EnvironmentRefs.PoolSize != 2 ||
		status.EnvironmentRefs.RegisteredWorkers != 2 ||
		status.EnvironmentRefs.SandboxWorkers != 1 ||
		status.EnvironmentRefs.GoroutineWorkers != 1 ||
		status.EnvironmentRefs.BackendCapableWorkers != 2 ||
		status.EnvironmentRefs.LaunchRecords != 2 ||
		status.EnvironmentRefs.ModelBound != 1 ||
		status.EnvironmentRefs.SessionBound != 1 ||
		status.EnvironmentRefs.CheckpointBound != 1 ||
		status.EnvironmentRefs.SandboxTemplateBound != 1 ||
		status.EnvironmentRefs.SkillBound != 1 ||
		status.EnvironmentRefs.MCPBound != 1 ||
		status.EnvironmentRefs.FormalHarnesses != 1 ||
		status.EnvironmentRefs.MissingHarnesses != 1 ||
		!status.EnvironmentRefs.PoolAvailable ||
		!status.EnvironmentRefs.Redacted ||
		status.EnvironmentRefs.ProvisioningController ||
		status.EnvironmentRefs.Scope != "local_environment_boundary" {
		t.Fatalf("expected cloned environment refs summary, got %#v", status.EnvironmentRefs)
	}
}
