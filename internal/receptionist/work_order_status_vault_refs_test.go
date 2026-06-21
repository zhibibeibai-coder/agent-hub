package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesVaultRefsObservation(t *testing.T) {
	vaultRefs := &WorkOrderVaultRefs{
		ProcessEnvRefs:     5,
		ProcessEnvSet:      2,
		ProcessEnvUnset:    3,
		MCPEnvRefs:         2,
		MCPBindingsWithEnv: 1,
		Redacted:           true,
		Scope:              "local_credential_boundary",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		VaultRefs: vaultRefs,
	})
	vaultRefs.ProcessEnvRefs = 99
	vaultRefs.Scope = "cloud Vault store completed"

	if status.VaultRefs == nil || status.VaultRefs.ProcessEnvRefs != 5 ||
		status.VaultRefs.ProcessEnvSet != 2 ||
		status.VaultRefs.ProcessEnvUnset != 3 ||
		status.VaultRefs.MCPEnvRefs != 2 ||
		status.VaultRefs.MCPBindingsWithEnv != 1 ||
		!status.VaultRefs.Redacted ||
		status.VaultRefs.Scope != "local_credential_boundary" {
		t.Fatalf("expected cloned vault refs summary, got %#v", status.VaultRefs)
	}
}
