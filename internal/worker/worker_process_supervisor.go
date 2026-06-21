package worker

import (
	"context"
	"fmt"
	"sort"
)

type WorkerProcessDiscovery interface {
	Snapshot(context.Context) (WorkerProcessDiscoverySnapshot, error)
}

type WorkerProcessSupervisor struct {
	Discovery WorkerProcessDiscovery
	last      map[string]string
}

type WorkerProcessSupervisionReport struct {
	Snapshot WorkerProcessDiscoverySnapshot  `json:"snapshot"`
	Ready    bool                            `json:"ready"`
	Events   []WorkerProcessSupervisionEvent `json:"events,omitempty"`
}

type WorkerProcessSupervisionEvent struct {
	Kind       string `json:"kind"`
	WorkerName string `json:"worker_name,omitempty"`
	From       string `json:"from,omitempty"`
	To         string `json:"to,omitempty"`
	Error      string `json:"error,omitempty"`
}

func NewWorkerProcessSupervisor(discovery WorkerProcessDiscovery) *WorkerProcessSupervisor {
	if discovery == nil {
		return nil
	}
	return &WorkerProcessSupervisor{Discovery: discovery, last: make(map[string]string)}
}

func (s *WorkerProcessSupervisor) Refresh(ctx context.Context) (WorkerProcessSupervisionReport, error) {
	if s == nil {
		return WorkerProcessSupervisionReport{}, nil
	}
	if err := ctx.Err(); err != nil {
		return WorkerProcessSupervisionReport{}, err
	}
	snapshot, err := s.Discovery.Snapshot(ctx)
	if err != nil {
		return WorkerProcessSupervisionReport{
			Events: []WorkerProcessSupervisionEvent{{Kind: "discovery_error", Error: err.Error()}},
		}, err
	}
	report := WorkerProcessSupervisionReport{
		Snapshot: snapshot,
		Ready:    snapshot.Ready > 0 && snapshot.Expired == 0 && snapshot.Invalid == 0,
	}
	report.Events = s.stateEvents(snapshot)
	return report, nil
}

func (s *WorkerProcessSupervisor) stateEvents(snapshot WorkerProcessDiscoverySnapshot) []WorkerProcessSupervisionEvent {
	next := make(map[string]string, len(snapshot.Workers))
	var events []WorkerProcessSupervisionEvent
	for _, worker := range snapshot.Workers {
		next[worker.Name] = worker.State
		before, seen := s.last[worker.Name]
		if !seen {
			events = append(events, WorkerProcessSupervisionEvent{
				Kind:       "worker_observed",
				WorkerName: worker.Name,
				To:         worker.State,
			})
			continue
		}
		if before != worker.State {
			events = append(events, WorkerProcessSupervisionEvent{
				Kind:       fmt.Sprintf("worker_%s", worker.State),
				WorkerName: worker.Name,
				From:       before,
				To:         worker.State,
			})
		}
	}
	missing := make([]string, 0, len(s.last))
	for name := range s.last {
		if _, ok := next[name]; !ok {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	for _, name := range missing {
		events = append(events, WorkerProcessSupervisionEvent{
			Kind:       "worker_missing",
			WorkerName: name,
			From:       s.last[name],
		})
	}
	s.last = next
	return events
}
