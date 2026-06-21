package worker

import (
	"context"
	"errors"
	"testing"
)

func TestWorkerProcessSupervisorReportsTTLExpiryTransition(t *testing.T) {
	discovery := &stubWorkerProcessDiscovery{snapshots: []WorkerProcessDiscoverySnapshot{
		{Workers: []WorkerProcessDiscoveryEntry{{Name: "remote-a", State: "ready"}}, Ready: 1},
		{Workers: []WorkerProcessDiscoveryEntry{{Name: "remote-a", State: "expired"}}, Expired: 1},
	}}
	supervisor := NewWorkerProcessSupervisor(discovery)

	first, err := supervisor.Refresh(context.Background())
	if err != nil {
		t.Fatalf("first Refresh returned error: %v", err)
	}
	if !first.Ready || len(first.Events) != 1 || first.Events[0].Kind != "worker_observed" {
		t.Fatalf("expected first ready observation, got %#v", first)
	}

	second, err := supervisor.Refresh(context.Background())
	if err != nil {
		t.Fatalf("second Refresh returned error: %v", err)
	}
	if second.Ready ||
		len(second.Events) != 1 ||
		second.Events[0].Kind != "worker_expired" ||
		second.Events[0].From != "ready" ||
		second.Events[0].To != "expired" {
		t.Fatalf("expected expired transition and not-ready report, got %#v", second)
	}
}

func TestWorkerProcessSupervisorTreatsInvalidAsNotReady(t *testing.T) {
	discovery := &stubWorkerProcessDiscovery{snapshots: []WorkerProcessDiscoverySnapshot{
		{
			Workers: []WorkerProcessDiscoveryEntry{
				{Name: "ready-a", State: "ready"},
				{Name: "bad-b", State: "invalid"},
			},
			Ready:   1,
			Invalid: 1,
		},
	}}
	supervisor := NewWorkerProcessSupervisor(discovery)

	report, err := supervisor.Refresh(context.Background())

	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if report.Ready {
		t.Fatalf("invalid worker-process entries must make supervision not ready: %#v", report)
	}
}

func TestWorkerProcessSupervisorReportsDiscoveryError(t *testing.T) {
	discovery := &stubWorkerProcessDiscovery{err: errors.New("registry unavailable")}
	supervisor := NewWorkerProcessSupervisor(discovery)

	report, err := supervisor.Refresh(context.Background())

	if err == nil {
		t.Fatal("expected discovery error")
	}
	if len(report.Events) != 1 ||
		report.Events[0].Kind != "discovery_error" ||
		report.Events[0].Error != "registry unavailable" {
		t.Fatalf("expected discovery_error event, got %#v", report.Events)
	}
}

type stubWorkerProcessDiscovery struct {
	snapshots []WorkerProcessDiscoverySnapshot
	err       error
	index     int
}

func (s *stubWorkerProcessDiscovery) Snapshot(context.Context) (WorkerProcessDiscoverySnapshot, error) {
	if s.err != nil {
		return WorkerProcessDiscoverySnapshot{}, s.err
	}
	if s.index >= len(s.snapshots) {
		return WorkerProcessDiscoverySnapshot{}, nil
	}
	snapshot := s.snapshots[s.index]
	s.index++
	return snapshot, nil
}
