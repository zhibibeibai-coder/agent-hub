package receptionist

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNotificationDispatcherJSONLTransportAdvancesCursorAfterDelivery(t *testing.T) {
	dir := t.TempDir()
	store := NewWorkOrderStore(filepath.Join(dir, "state.json"))
	task := store.Create("write report", "E:\\repo", RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "completed"
		task.Summary = "ready"
	})

	outboxPath := filepath.Join(dir, "events.jsonl")
	cursorPath := filepath.Join(dir, "events.cursor")
	dispatcher := NewWorkOrderNotificationDispatcher(store, cursorPath, NewJSONLNotificationTransport(outboxPath))

	written, err := dispatcher.Flush(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if written != 2 {
		t.Fatalf("expected two events, got %d", written)
	}
	if records := readOutboxRecords(t, outboxPath); len(records) != 2 || records[1].Status != "completed" {
		t.Fatalf("unexpected records: %#v", records)
	}
	cursorData, err := os.ReadFile(cursorPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(cursorData), "seq:") {
		t.Fatalf("cursor should be persisted, got %q", string(cursorData))
	}

	written, err = dispatcher.Flush(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if written != 0 {
		t.Fatalf("second flush should not duplicate events, got %d", written)
	}
}

func TestNotificationDispatcherWebhookTransportPostsBatchAndAdvancesCursor(t *testing.T) {
	dir := t.TempDir()
	store := NewWorkOrderStore(filepath.Join(dir, "state.json"))
	task := store.Create("write report", "E:\\repo", RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "completed"
		task.Summary = "ready"
	})

	var payload WorkOrderNotificationWebhookPayload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("unexpected request: method=%s content-type=%s", r.Method, r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	cursorPath := filepath.Join(dir, "webhook.cursor")
	dispatcher := NewWorkOrderNotificationDispatcher(store, cursorPath, NewWebhookNotificationTransport(server.URL, server.Client()))
	written, err := dispatcher.Flush(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if written != 2 || payload.Type != "work_order_notifications" || payload.Count != 2 || len(payload.Events) != 2 {
		t.Fatalf("unexpected webhook payload/write count: written=%d payload=%#v", written, payload)
	}
	if payload.Events[1].Status != "completed" || payload.Events[1].Cursor == "" {
		t.Fatalf("webhook payload missing completed event refs: %#v", payload.Events)
	}
	if _, err := os.Stat(cursorPath); err != nil {
		t.Fatalf("cursor should advance after webhook success: %v", err)
	}
}

func TestNotificationDispatcherDoesNotAdvanceCursorWhenWebhookFails(t *testing.T) {
	dir := t.TempDir()
	store := NewWorkOrderStore(filepath.Join(dir, "state.json"))
	store.Create("write report", "E:\\repo", RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("try later"))
	}))
	defer server.Close()

	cursorPath := filepath.Join(dir, "webhook.cursor")
	dispatcher := NewWorkOrderNotificationDispatcher(store, cursorPath, NewWebhookNotificationTransport(server.URL, server.Client()))
	written, err := dispatcher.Flush(context.Background())
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("expected webhook failure, written=%d err=%v", written, err)
	}
	if written != 0 {
		t.Fatalf("failed delivery must not report delivered records, got %d", written)
	}
	if _, err := os.Stat(cursorPath); !os.IsNotExist(err) {
		t.Fatalf("cursor must not advance after failed webhook, err=%v", err)
	}
}
