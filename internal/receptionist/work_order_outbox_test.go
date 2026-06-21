package receptionist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkOrderNotificationOutboxFlushesNewEventsAndCursor(t *testing.T) {
	dir := t.TempDir()
	store := NewWorkOrderStore(filepath.Join(dir, "state.json"))
	task := store.Create("write report", "E:\\repo", RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "completed"
		task.Summary = "ready"
	})

	outboxPath := filepath.Join(dir, "events.jsonl")
	cursorPath := filepath.Join(dir, "events.cursor")
	outbox := NewWorkOrderNotificationOutbox(store, outboxPath, cursorPath)

	written, err := outbox.Flush()
	if err != nil {
		t.Fatal(err)
	}
	if written != 2 {
		t.Fatalf("expected two initial events, got %d", written)
	}
	records := readOutboxRecords(t, outboxPath)
	if len(records) != 2 || records[1].Status != "completed" || records[1].Cursor == "" {
		t.Fatalf("unexpected outbox records: %#v", records)
	}
	cursorData, err := os.ReadFile(cursorPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(cursorData), "seq:") {
		t.Fatalf("cursor should be persisted, got %q", string(cursorData))
	}

	written, err = outbox.Flush()
	if err != nil {
		t.Fatal(err)
	}
	if written != 0 {
		t.Fatalf("second flush should not duplicate records, wrote %d", written)
	}
}

func TestWorkOrderNotificationOutboxRejectsInvalidCursor(t *testing.T) {
	dir := t.TempDir()
	store := NewWorkOrderStore(filepath.Join(dir, "state.json"))
	store.Create("write report", "E:\\repo", RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	cursorPath := filepath.Join(dir, "events.cursor")
	if err := os.WriteFile(cursorPath, []byte("bad-cursor"), 0644); err != nil {
		t.Fatal(err)
	}

	outbox := NewWorkOrderNotificationOutbox(store, filepath.Join(dir, "events.jsonl"), cursorPath)
	if _, err := outbox.Flush(); err == nil {
		t.Fatal("invalid cursor should fail closed")
	}
}

func readOutboxRecords(t *testing.T, path string) []WorkOrderNotificationOutboxRecord {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	records := make([]WorkOrderNotificationOutboxRecord, 0, len(lines))
	for _, line := range lines {
		var record WorkOrderNotificationOutboxRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
	return records
}
