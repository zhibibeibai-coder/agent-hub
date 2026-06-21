package receptionist

import (
	"strings"
	"testing"
	"time"
)

func TestNotificationCursorRoundTrip(t *testing.T) {
	cursor := FormatNotificationCursor(42)
	sequence, ok := ParseNotificationCursor(cursor)
	if !ok || sequence != 42 {
		t.Fatalf("cursor should round-trip, got sequence=%d ok=%v", sequence, ok)
	}
	if _, ok := ParseNotificationCursor("not-a-cursor"); ok {
		t.Fatal("invalid cursor should be rejected")
	}
}

func TestRenderWorkOrderNotifications(t *testing.T) {
	out := RenderWorkOrderNotifications([]WorkOrderNotification{{
		Sequence: 7,
		Cursor:   FormatNotificationCursor(7),
		TaskID:   3,
		Goal:     "write report",
		Event: WorkOrderTimelineEvent{
			Sequence: 7,
			At:       time.Date(2026, 6, 6, 12, 0, 0, 0, time.UTC),
			Kind:     "status_changed",
			Status:   "completed",
			Summary:  "report ready",
		},
	}})
	for _, want := range []string{
		"Work Order Events",
		"#3 status_changed",
		"cursor=seq:7",
		"status=completed",
		"summary=report ready",
		"next_cursor: seq:7",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("notification output missing %q:\n%s", want, out)
		}
	}
}
