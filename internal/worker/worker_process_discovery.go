package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerProcessDiscoveryEntry struct {
	Name            string            `json:"name"`
	Backend         types.BackendType `json:"backend,omitempty"`
	State           string            `json:"state"`
	Health          string            `json:"health,omitempty"`
	Readiness       string            `json:"readiness,omitempty"`
	LastHeartbeat   string            `json:"last_heartbeat,omitempty"`
	LaunchRequestID string            `json:"launch_request_id,omitempty"`
}

type WorkerProcessDiscoverySnapshot struct {
	Workers  []WorkerProcessDiscoveryEntry `json:"workers,omitempty"`
	Ready    int                           `json:"ready"`
	Draining int                           `json:"draining"`
	Retired  int                           `json:"retired"`
	Expired  int                           `json:"expired"`
	Invalid  int                           `json:"invalid"`
}

type FileWorkerProcessDiscovery struct {
	Path  string
	TTL   time.Duration
	Clock func() time.Time
}

func NewFileWorkerProcessDiscovery(path string, ttl time.Duration) *FileWorkerProcessDiscovery {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	return &FileWorkerProcessDiscovery{Path: path, TTL: ttl, Clock: time.Now}
}

func (d *FileWorkerProcessDiscovery) Snapshot(ctx context.Context) (WorkerProcessDiscoverySnapshot, error) {
	if d == nil {
		return WorkerProcessDiscoverySnapshot{}, nil
	}
	if err := ctx.Err(); err != nil {
		return WorkerProcessDiscoverySnapshot{}, err
	}
	data, err := os.ReadFile(d.Path)
	if err != nil {
		return WorkerProcessDiscoverySnapshot{}, err
	}
	var doc fileWorkerRegistry
	if err := json.Unmarshal(data, &doc); err != nil {
		return WorkerProcessDiscoverySnapshot{}, fmt.Errorf("parse worker process discovery registry: %w", err)
	}
	snapshot := WorkerProcessDiscoverySnapshot{}
	now := d.now()
	for _, registration := range doc.Workers {
		if !strings.EqualFold(strings.TrimSpace(registration.Type), "worker-process") {
			continue
		}
		entry := workerProcessDiscoveryEntry(registration, now, d.TTL)
		snapshot.Workers = append(snapshot.Workers, entry)
		switch entry.State {
		case "ready":
			snapshot.Ready++
		case "draining":
			snapshot.Draining++
		case "retired":
			snapshot.Retired++
		case "expired":
			snapshot.Expired++
		default:
			snapshot.Invalid++
		}
	}
	sort.Slice(snapshot.Workers, func(i, j int) bool {
		return snapshot.Workers[i].Name < snapshot.Workers[j].Name
	})
	return snapshot, nil
}

func workerProcessDiscoveryEntry(reg fileWorkerRegistration, now time.Time, ttl time.Duration) WorkerProcessDiscoveryEntry {
	entry := WorkerProcessDiscoveryEntry{
		Name:            strings.TrimSpace(reg.Name),
		Backend:         backendFromRegistration(reg),
		Health:          strings.ToLower(strings.TrimSpace(reg.Health)),
		Readiness:       strings.ToLower(strings.TrimSpace(reg.Readiness)),
		LastHeartbeat:   strings.TrimSpace(reg.LastHeartbeat),
		LaunchRequestID: strings.TrimSpace(reg.LaunchRequestID),
	}
	if registrationIsExpired(reg, now, ttl) {
		entry.State = "expired"
		return entry
	}
	if err := validateRegistrationContract(reg); err != nil {
		entry.State = "invalid"
		return entry
	}
	if entry.Health != "healthy" {
		entry.State = "invalid"
		return entry
	}
	switch entry.Readiness {
	case "ready", "draining", "retired":
		entry.State = entry.Readiness
	default:
		entry.State = "invalid"
	}
	return entry
}

func (d *FileWorkerProcessDiscovery) now() time.Time {
	if d.Clock == nil {
		return time.Now().UTC()
	}
	return d.Clock().UTC()
}
