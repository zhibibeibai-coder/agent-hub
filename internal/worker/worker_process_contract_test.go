package worker

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestDefaultWorkerProcessContractDefinesRemoteWorkerBoundary(t *testing.T) {
	contract := DefaultWorkerProcessContract("sandbox-worker-1", types.BackendSandbox)
	if err := ValidateWorkerProcessContract(contract); err != nil {
		t.Fatalf("default worker process contract should validate: %v", err)
	}
	if contract.Version != WorkerProcessContractV1 ||
		contract.WorkerID != "sandbox-worker-1" ||
		contract.Backend != types.BackendSandbox {
		t.Fatalf("unexpected worker identity contract: %#v", contract)
	}
	if contract.Heartbeat.TTLSeconds <= contract.Heartbeat.IntervalSeconds ||
		!hasString(contract.Heartbeat.HealthStates, "healthy") ||
		!hasString(contract.Heartbeat.ReadinessStates, "draining") {
		t.Fatalf("heartbeat/readiness contract incomplete: %#v", contract.Heartbeat)
	}
	if !contract.AcceptedTask.RequireTaskID ||
		!contract.AcceptedTask.RequireNodeID ||
		!contract.AcceptedTask.RequireSessionID ||
		!contract.AcceptedTask.RequireCheckpointID ||
		!contract.AcceptedTask.RequireWorkspaceSnapshot {
		t.Fatalf("accepted task contract must require task/session/checkpoint/workspace refs: %#v", contract.AcceptedTask)
	}
	if !contract.Result.RequireStatus || !contract.Result.RequireDuration ||
		!contract.Result.RequireArtifactRef || !contract.Result.RequireLogRef {
		t.Fatalf("result contract must require status/duration/artifact/log refs: %#v", contract.Result)
	}
	if !contract.Retirement.SupportsDrain || !contract.Retirement.SupportsCancel ||
		!contract.Retirement.SupportsRelease {
		t.Fatalf("retirement contract must support drain/cancel/release: %#v", contract.Retirement)
	}
	if contract.Boundary.SecretInjection != "refs_only" ||
		!contract.Boundary.LogsRedacted ||
		!contract.Boundary.ArtifactRefsOnly ||
		!contract.Boundary.NoRawEnvValues {
		t.Fatalf("credential boundary should be refs-only and redacted: %#v", contract.Boundary)
	}
}

func TestValidateWorkerProcessContractFailsClosedForMissingBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*WorkerProcessContract)
		want   string
	}{
		{
			name: "unsupported version",
			mutate: func(c *WorkerProcessContract) {
				c.Version = "future-contract"
			},
			want: "unsupported worker process contract version",
		},
		{
			name: "missing heartbeat ttl",
			mutate: func(c *WorkerProcessContract) {
				c.Heartbeat.TTLSeconds = c.Heartbeat.IntervalSeconds
			},
			want: "heartbeat",
		},
		{
			name: "missing checkpoint ref",
			mutate: func(c *WorkerProcessContract) {
				c.AcceptedTask.RequireCheckpointID = false
			},
			want: "accepted task",
		},
		{
			name: "backend mismatch",
			mutate: func(c *WorkerProcessContract) {
				c.AcceptedTask.AllowedBackends = []types.BackendType{types.BackendGoroutine}
			},
			want: "must include backend",
		},
		{
			name: "missing artifact ref",
			mutate: func(c *WorkerProcessContract) {
				c.Result.RequireArtifactRef = false
			},
			want: "result schema",
		},
		{
			name: "missing release",
			mutate: func(c *WorkerProcessContract) {
				c.Retirement.SupportsRelease = false
			},
			want: "retirement",
		},
		{
			name: "raw secrets allowed",
			mutate: func(c *WorkerProcessContract) {
				c.Boundary.SecretInjection = "raw_env"
			},
			want: "refs-only secrets",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contract := DefaultWorkerProcessContract("sandbox-worker-1", types.BackendSandbox)
			tt.mutate(&contract)
			err := ValidateWorkerProcessContract(contract)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected validation error containing %q, got %v", tt.want, err)
			}
		})
	}
}
