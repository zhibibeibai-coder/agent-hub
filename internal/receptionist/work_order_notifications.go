package receptionist

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const notificationCursorPrefix = "seq:"

func FormatNotificationCursor(sequence int64) string {
	if sequence <= 0 {
		return notificationCursorPrefix + "0"
	}
	return notificationCursorPrefix + strconv.FormatInt(sequence, 10)
}

func ParseNotificationCursor(input string) (int64, bool) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, true
	}
	trimmed = strings.TrimPrefix(trimmed, notificationCursorPrefix)
	sequence, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || sequence < 0 {
		return 0, false
	}
	return sequence, true
}

func RenderWorkOrderNotifications(notifications []WorkOrderNotification) string {
	if len(notifications) == 0 {
		return "No new work-order events.\n"
	}
	var b strings.Builder
	b.WriteString("=== Work Order Events ===\n")
	for _, notification := range notifications {
		event := notification.Event
		at := event.At.Format(time.RFC3339)
		b.WriteString(fmt.Sprintf("%s #%d %s cursor=%s", at, notification.TaskID, event.Kind, notification.Cursor))
		if event.Status != "" {
			b.WriteString(" status=" + event.Status)
		}
		if event.Summary != "" {
			b.WriteString(" summary=" + truncateTimelineText(event.Summary, 120))
		}
		if event.Waiting != "" {
			b.WriteString(" waiting=" + truncateTimelineText(event.Waiting, 80))
		}
		if event.Error != "" {
			b.WriteString(" error=" + truncateTimelineText(event.Error, 80))
		}
		b.WriteString("\n")
	}
	last := notifications[len(notifications)-1]
	b.WriteString(fmt.Sprintf("next_cursor: %s\n", last.Cursor))
	return b.String()
}
