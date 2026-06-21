package receptionist

import "testing"

func TestParseDeskActionRoutesCancelSeparatelyFromReject(t *testing.T) {
	action, ok := ParseDeskAction("cancel task 6")
	if !ok {
		t.Fatal("expected cancel task to parse as desk action")
	}
	if action.Kind != DeskActionCancel || action.TaskID != 6 {
		t.Fatalf("expected cancel action for task 6, got %#v", action)
	}
}
