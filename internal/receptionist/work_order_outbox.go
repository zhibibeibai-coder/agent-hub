package receptionist

import (
	"context"
	"time"
)

const DefaultNotificationOutboxLimit = DefaultNotificationDispatchLimit

type WorkOrderNotificationOutbox struct {
	store      *WorkOrderStore
	outboxPath string
	cursorPath string
	limit      int
}

type WorkOrderNotificationOutboxRecord struct {
	Sequence int64     `json:"sequence"`
	Cursor   string    `json:"cursor"`
	TaskID   int       `json:"task_id"`
	Goal     string    `json:"goal"`
	At       time.Time `json:"at"`
	Kind     string    `json:"kind"`
	Status   string    `json:"status,omitempty"`
	Summary  string    `json:"summary,omitempty"`
	Detail   string    `json:"detail,omitempty"`
	Waiting  string    `json:"waiting,omitempty"`
	Error    string    `json:"error,omitempty"`
}

func NewWorkOrderNotificationOutbox(store *WorkOrderStore, outboxPath, cursorPath string) *WorkOrderNotificationOutbox {
	return &WorkOrderNotificationOutbox{
		store:      store,
		outboxPath: outboxPath,
		cursorPath: cursorPath,
		limit:      DefaultNotificationOutboxLimit,
	}
}

func (o *WorkOrderNotificationOutbox) Flush() (int, error) {
	dispatcher := NewWorkOrderNotificationDispatcher(o.store, o.cursorPath, NewJSONLNotificationTransport(o.outboxPath))
	dispatcher.limit = o.limit
	return dispatcher.Flush(context.Background())
}

func notificationRecord(notification WorkOrderNotification) WorkOrderNotificationOutboxRecord {
	event := notification.Event
	return WorkOrderNotificationOutboxRecord{
		Sequence: notification.Sequence,
		Cursor:   notification.Cursor,
		TaskID:   notification.TaskID,
		Goal:     notification.Goal,
		At:       event.At,
		Kind:     event.Kind,
		Status:   event.Status,
		Summary:  event.Summary,
		Detail:   event.Detail,
		Waiting:  event.Waiting,
		Error:    event.Error,
	}
}
