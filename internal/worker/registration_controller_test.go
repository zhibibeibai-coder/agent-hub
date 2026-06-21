package worker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerRegistrationControllerAppliesLiveRegistrations(t *testing.T) {
	now := time.Date(2026, 6, 9, 12, 0, 0, 0, time.UTC)
	registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
	if err := os.WriteFile(registryPath, []byte(`{"workers":[{"name":"remote-b","type":"goroutine","last_heartbeat":"2026-06-09T11:59:59Z"},{"name":"remote-a","type":"goroutine","last_heartbeat":"2026-06-09T12:00:00Z"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	pool := NewPool([]orchestrator.Worker{NewGoroutineWorker("old", llm.NewClient(llm.Config{}))}, PoolConfig{Size: 2})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	var events []WorkerRosterEvent
	controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now
	}), WithWorkerRegistrationEvents(func(e WorkerRosterEvent) {
		events = append(events, e)
	}))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	workers := pool.Workers()
	if len(workers) != 2 || workers[0].Name() != "remote-a" || workers[1].Name() != "remote-b" {
		t.Fatalf("expected sorted live registered workers, got %#v", workers)
	}
	if !pool.SupportsBackend(types.BackendGoroutine) {
		t.Fatalf("registered workers should preserve goroutine backend support")
	}
	if !hasRosterEvent(events, "applied") || !hasRosterEvent(events, "worker_retired") {
		t.Fatalf("expected applied and old worker retirement events, got %#v", events)
	}
}

func TestWorkerRegistrationControllerTracksWorkerProcessWithoutPoolAdmission(t *testing.T) {
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
	if err := os.WriteFile(registryPath, []byte(`{"workers":[{"name":"queued-worker","type":"worker-process","backend":"goroutine","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready","launch_request_id":"req-worker-process"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	pool := NewPool(nil, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	launchStatus := NewWorkerLaunchStatusStore(filepath.Join(t.TempDir(), "launch-status.json")).WithClock(func() time.Time {
		return now
	})
	controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now
	}), WithWorkerRegistrationLaunchStatusStore(launchStatus))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if workers := pool.Workers(); len(workers) != 0 {
		t.Fatalf("worker-process queue daemon registration must not enter pool, got %#v", workers)
	}
	entries, err := launchStatus.LoadEntries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	entry := entries["req-worker-process"]
	if entry.State != "admitted" || entry.Backend != types.BackendGoroutine {
		t.Fatalf("expected admitted launch status with goroutine backend, got %#v", entry)
	}
}

func TestWorkerRegistrationControllerAllowsWorkerProcessLifecycleReadinessWithoutPoolAdmission(t *testing.T) {
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	for _, readiness := range []string{"draining", "retired"} {
		t.Run(readiness, func(t *testing.T) {
			registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
			doc := `{"workers":[{"name":"queued-worker","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"` + readiness + `","launch_request_id":"req-worker-process"}]}`
			if err := os.WriteFile(registryPath, []byte(doc), 0644); err != nil {
				t.Fatal(err)
			}
			pool := NewPool(nil, PoolConfig{Size: 1})
			registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "sandbox_only"})
			lifecycle := NewWorkerLifecycleController(pool, registry)
			launchStatus := NewWorkerLaunchStatusStore(filepath.Join(t.TempDir(), "launch-status.json")).WithClock(func() time.Time {
				return now
			})
			controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
				Path: registryPath,
				TTL:  30 * time.Second,
			}, WithWorkerRegistrationClock(func() time.Time {
				return now
			}), WithWorkerRegistrationLaunchStatusStore(launchStatus))

			if err := controller.Refresh(context.Background()); err != nil {
				t.Fatalf("Refresh returned error for worker-process %s: %v", readiness, err)
			}
			if workers := pool.Workers(); len(workers) != 0 {
				t.Fatalf("worker-process %s registration must not enter pool, got %#v", readiness, workers)
			}
		})
	}
}

func TestWorkerRegistrationControllerExpiresStaleRegistrations(t *testing.T) {
	now := time.Date(2026, 6, 9, 12, 0, 0, 0, time.UTC)
	registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
	if err := os.WriteFile(registryPath, []byte(`{"workers":[{"name":"remote-a","type":"goroutine","last_heartbeat":"2026-06-09T12:00:00Z"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	remote := NewGoroutineWorker("remote-a", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{remote}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	var events []WorkerRosterEvent
	controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now.Add(time.Minute)
	}), WithWorkerRegistrationEvents(func(e WorkerRosterEvent) {
		events = append(events, e)
	}))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if workers := pool.Workers(); len(workers) != 0 {
		t.Fatalf("stale registration should retire active worker, got %#v", workers)
	}
	if !hasRosterEvent(events, "applied") || !hasRosterEvent(events, "worker_retired") {
		t.Fatalf("expected applied empty desired and retired event, got %#v", events)
	}
}

func TestWorkerRegistrationControllerRejectsBadRegistryWithoutClearingPool(t *testing.T) {
	registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
	if err := os.WriteFile(registryPath, []byte(`{"workers":[{"name":"bad","type":"unknown"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	stable := NewGoroutineWorker("stable", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{stable}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	var event WorkerRosterEvent
	controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{Path: registryPath}, WithWorkerRegistrationEvents(func(e WorkerRosterEvent) {
		event = e
	}))

	err := controller.Refresh(context.Background())
	if err == nil {
		t.Fatalf("expected unsupported registered worker type to fail")
	}
	if event.Kind != "error" || !strings.Contains(event.Error, "unsupported worker type") {
		t.Fatalf("expected diagnostic error event, got %#v", event)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "stable" {
		t.Fatalf("bad registry must not clear existing workers, got %#v", workers)
	}
}

func TestWorkerRegistrationControllerRejectsUnsupportedContractWithoutClearingPool(t *testing.T) {
	now := time.Date(2026, 6, 10, 10, 0, 0, 0, time.UTC)
	registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
	if err := os.WriteFile(registryPath, []byte(`{"workers":[{"name":"remote-a","type":"goroutine","last_heartbeat":"2026-06-10T10:00:00Z","contract_version":"future-contract"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	stable := NewGoroutineWorker("stable", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{stable}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	var event WorkerRosterEvent
	controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now
	}), WithWorkerRegistrationEvents(func(e WorkerRosterEvent) {
		event = e
	}))

	err := controller.Refresh(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unsupported contract_version") {
		t.Fatalf("expected unsupported contract error, got %v", err)
	}
	if event.Kind != "error" || !strings.Contains(event.Error, "unsupported contract_version") {
		t.Fatalf("expected diagnostic error event, got %#v", event)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "stable" {
		t.Fatalf("bad contract must not clear existing workers, got %#v", workers)
	}
}

func TestWorkerRegistrationControllerRejectsContractWorkerThatIsNotReady(t *testing.T) {
	now := time.Date(2026, 6, 10, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		registration string
		want         string
	}{
		{
			name:         "unhealthy",
			registration: `{"workers":[{"name":"remote-a","type":"sandbox","last_heartbeat":"2026-06-10T10:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"unhealthy","readiness":"ready"}]}`,
			want:         "healthy health",
		},
		{
			name:         "draining",
			registration: `{"workers":[{"name":"remote-a","type":"sandbox","last_heartbeat":"2026-06-10T10:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"draining"}]}`,
			want:         "ready readiness",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
			if err := os.WriteFile(registryPath, []byte(tt.registration), 0644); err != nil {
				t.Fatal(err)
			}
			stable := NewGoroutineWorker("stable", llm.NewClient(llm.Config{}))
			pool := NewPool([]orchestrator.Worker{stable}, PoolConfig{Size: 1})
			registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
			lifecycle := NewWorkerLifecycleController(pool, registry)
			controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
				Path: registryPath,
				TTL:  30 * time.Second,
			}, WithWorkerRegistrationClock(func() time.Time {
				return now
			}))

			err := controller.Refresh(context.Background())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected readiness contract error containing %q, got %v", tt.want, err)
			}
			workers := pool.Workers()
			if len(workers) != 1 || workers[0].Name() != "stable" {
				t.Fatalf("not-ready contract worker must not clear existing workers, got %#v", workers)
			}
		})
	}
}
