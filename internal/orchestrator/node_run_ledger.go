package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// NodeRunLedger is the coordinator-owned persistence seam for DAG node facts.
//
// Workers still return only Result values; they do not own this ledger. A cloud
// control-plane adapter can replace FileNodeRunLedger without moving state back
// into receptionist, session, or worker code.
type NodeRunLedger interface {
	RecordNodeRun(ctx context.Context, record NodeRunRecord) error
	ListNodeRuns(ctx context.Context, runID string) ([]NodeRunRecord, error)
	Description() string
}

type FileNodeRunLedger struct {
	path    string
	mu      sync.Mutex
	records map[string]map[string]NodeRunRecord
}

type nodeRunLedgerState struct {
	Runs map[string]map[string]NodeRunRecord `json:"runs"`
}

func NewFileNodeRunLedger(path string) (*FileNodeRunLedger, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("node run ledger path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("create node run ledger directory: %w", err)
	}
	ledger := &FileNodeRunLedger{
		path:    path,
		records: make(map[string]map[string]NodeRunRecord),
	}
	if err := ledger.load(); err != nil {
		return nil, err
	}
	return ledger, nil
}

func (l *FileNodeRunLedger) RecordNodeRun(ctx context.Context, record NodeRunRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	runID := strings.TrimSpace(record.RunID)
	nodeID := strings.TrimSpace(record.NodeID)
	if runID == "" {
		return fmt.Errorf("node run record requires run_id")
	}
	if nodeID == "" {
		return fmt.Errorf("node run record requires node_id")
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.records[runID] == nil {
		l.records[runID] = make(map[string]NodeRunRecord)
	}
	l.records[runID][nodeID] = record
	return l.saveLocked()
}

func (l *FileNodeRunLedger) ListNodeRuns(ctx context.Context, runID string) ([]NodeRunRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	runID = strings.TrimSpace(runID)
	l.mu.Lock()
	defer l.mu.Unlock()

	var out []NodeRunRecord
	for _, record := range l.records[runID] {
		out = append(out, record)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].NodeID < out[j].NodeID
		}
		return out[i].StartedAt.Before(out[j].StartedAt)
	})
	return out, nil
}

func (l *FileNodeRunLedger) Description() string {
	return "file:" + l.path
}

func (l *FileNodeRunLedger) load() error {
	data, err := os.ReadFile(l.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read node run ledger: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil
	}
	var state nodeRunLedgerState
	if err := json.Unmarshal(data, &state); err != nil {
		return fmt.Errorf("unmarshal node run ledger: %w", err)
	}
	if state.Runs != nil {
		l.records = state.Runs
	}
	if l.records == nil {
		l.records = make(map[string]map[string]NodeRunRecord)
	}
	return nil
}

func (l *FileNodeRunLedger) saveLocked() error {
	state := nodeRunLedgerState{Runs: l.records}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal node run ledger: %w", err)
	}
	if err := os.WriteFile(l.path, data, 0644); err != nil {
		return fmt.Errorf("write node run ledger: %w", err)
	}
	return nil
}
