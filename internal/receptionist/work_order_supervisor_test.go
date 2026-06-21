package receptionist

import (
	"context"
	"errors"
	"testing"
)

type daemonRunnerFunc func(context.Context) error

func (f daemonRunnerFunc) Run(ctx context.Context) error {
	return f(ctx)
}

func TestWorkOrderSupervisorRestartsDaemonAfterErrors(t *testing.T) {
	runs := 0
	var events []WorkOrderSupervisorEvent
	supervisor := NewWorkOrderSupervisor(
		daemonRunnerFunc(func(ctx context.Context) error {
			runs++
			return errors.New("transient daemon error")
		}),
		WithWorkOrderSupervisorRestartBackoff(0),
		WithWorkOrderSupervisorMaxRestarts(2),
		WithWorkOrderSupervisorEvents(func(event WorkOrderSupervisorEvent) {
			events = append(events, event)
		}),
	)

	err := supervisor.Run(context.Background())
	if err == nil || err.Error() != "transient daemon error" {
		t.Fatalf("expected final daemon error, got %v", err)
	}
	if runs != 3 {
		t.Fatalf("expected initial run plus 2 restarts, got %d", runs)
	}
	if len(events) != 3 ||
		events[0].Kind != "restarting" ||
		events[1].Kind != "restarting" ||
		events[2].Kind != "stopped" {
		t.Fatalf("unexpected supervisor events: %#v", events)
	}
}

func TestWorkOrderSupervisorRecoversDaemonPanicAndRestarts(t *testing.T) {
	runs := 0
	var events []WorkOrderSupervisorEvent
	supervisor := NewWorkOrderSupervisor(
		daemonRunnerFunc(func(ctx context.Context) error {
			runs++
			if runs == 1 {
				panic("daemon blew up")
			}
			return nil
		}),
		WithWorkOrderSupervisorRestartBackoff(0),
		WithWorkOrderSupervisorMaxRestarts(1),
		WithWorkOrderSupervisorEvents(func(event WorkOrderSupervisorEvent) {
			events = append(events, event)
		}),
	)

	if err := supervisor.Run(context.Background()); err != nil {
		t.Fatalf("expected supervisor to recover and finish cleanly, got %v", err)
	}
	if runs != 2 {
		t.Fatalf("expected panic run plus recovered run, got %d", runs)
	}
	if len(events) != 1 || events[0].Kind != "restarting" || events[0].RestartCount != 1 {
		t.Fatalf("unexpected supervisor events: %#v", events)
	}
}
