package receptionist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const DefaultNotificationDispatchLimit = 100

type WorkOrderNotificationTransport interface {
	Deliver(ctx context.Context, records []WorkOrderNotificationOutboxRecord) error
	Description() string
}

type WorkOrderNotificationDispatcher struct {
	store      *WorkOrderStore
	cursorPath string
	limit      int
	transport  WorkOrderNotificationTransport
}

func NewWorkOrderNotificationDispatcher(store *WorkOrderStore, cursorPath string, transport WorkOrderNotificationTransport) *WorkOrderNotificationDispatcher {
	return &WorkOrderNotificationDispatcher{
		store:      store,
		cursorPath: cursorPath,
		limit:      DefaultNotificationDispatchLimit,
		transport:  transport,
	}
}

func (d *WorkOrderNotificationDispatcher) Flush(ctx context.Context) (int, error) {
	if d == nil || d.store == nil || d.transport == nil {
		return 0, fmt.Errorf("notification dispatcher is not configured")
	}
	if strings.TrimSpace(d.cursorPath) == "" {
		return 0, fmt.Errorf("notification cursor path is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	afterSequence, err := readNotificationCursor(d.cursorPath)
	if err != nil {
		return 0, err
	}
	limit := d.limit
	if limit <= 0 {
		limit = DefaultNotificationDispatchLimit
	}
	notifications := d.store.NotificationsSince(afterSequence, limit)
	if len(notifications) == 0 {
		return 0, nil
	}
	records := make([]WorkOrderNotificationOutboxRecord, 0, len(notifications))
	for _, notification := range notifications {
		records = append(records, notificationRecord(notification))
	}
	if err := d.transport.Deliver(ctx, records); err != nil {
		return 0, err
	}
	last := notifications[len(notifications)-1]
	if err := writeNotificationCursor(d.cursorPath, last.Sequence); err != nil {
		return 0, err
	}
	return len(records), nil
}

type JSONLNotificationTransport struct {
	path string
}

func NewJSONLNotificationTransport(path string) *JSONLNotificationTransport {
	return &JSONLNotificationTransport{path: path}
}

func (t *JSONLNotificationTransport) Deliver(ctx context.Context, records []WorkOrderNotificationOutboxRecord) error {
	if strings.TrimSpace(t.path) == "" {
		return fmt.Errorf("notification outbox path is required")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if err := os.MkdirAll(filepath.Dir(t.path), 0755); err != nil {
		return err
	}
	file, err := os.OpenFile(t.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	for _, record := range records {
		if err := encoder.Encode(record); err != nil {
			_ = file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	return nil
}

func (t *JSONLNotificationTransport) Description() string {
	return "jsonl:" + filepath.Clean(t.path)
}

type WebhookNotificationTransport struct {
	url    string
	client *http.Client
}

type WorkOrderNotificationWebhookPayload struct {
	Type   string                              `json:"type"`
	Count  int                                 `json:"count"`
	Events []WorkOrderNotificationOutboxRecord `json:"events"`
}

func NewWebhookNotificationTransport(url string, client *http.Client) *WebhookNotificationTransport {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &WebhookNotificationTransport{url: url, client: client}
}

func (t *WebhookNotificationTransport) Deliver(ctx context.Context, records []WorkOrderNotificationOutboxRecord) error {
	if strings.TrimSpace(t.url) == "" {
		return fmt.Errorf("notification webhook URL is required")
	}
	payload := WorkOrderNotificationWebhookPayload{
		Type:   "work_order_notifications",
		Count:  len(records),
		Events: append([]WorkOrderNotificationOutboxRecord(nil), records...),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "agent-hub-work-order-daemon")

	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("notification webhook returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

func (t *WebhookNotificationTransport) Description() string {
	return "webhook:" + t.url
}

func readNotificationCursor(path string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	sequence, ok := ParseNotificationCursor(string(data))
	if !ok {
		return 0, fmt.Errorf("invalid notification cursor in %s", path)
	}
	return sequence, nil
}

func writeNotificationCursor(path string, sequence int64) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(FormatNotificationCursor(sequence)), 0644)
}
