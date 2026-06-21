package receptionist

import (
	"context"
	"fmt"
	"time"
)

const DefaultWorkOrderSupervisorRestartBackoff = 2 * time.Second

type WorkOrderDaemonRunner interface {
	Run(ctx context.Context) error
}

type WorkOrderSupervisorEvent struct {
	Kind         string
	RestartCount int
	Error        string
}

type WorkOrderSupervisor struct {
	runner         WorkOrderDaemonRunner
	restartBackoff time.Duration
	maxRestarts    int
	onEvent        func(WorkOrderSupervisorEvent)
}

type WorkOrderSupervisorOption func(*WorkOrderSupervisor)

func NewWorkOrderSupervisor(runner WorkOrderDaemonRunner, opts ...WorkOrderSupervisorOption) *WorkOrderSupervisor {
	s := &WorkOrderSupervisor{
		runner:         runner,
		restartBackoff: DefaultWorkOrderSupervisorRestartBackoff,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func WithWorkOrderSupervisorRestartBackoff(backoff time.Duration) WorkOrderSupervisorOption {
	return func(s *WorkOrderSupervisor) {
		if backoff >= 0 {
			s.restartBackoff = backoff
		}
	}
}

func WithWorkOrderSupervisorMaxRestarts(maxRestarts int) WorkOrderSupervisorOption {
	return func(s *WorkOrderSupervisor) {
		s.maxRestarts = maxRestarts
	}
}

func WithWorkOrderSupervisorEvents(onEvent func(WorkOrderSupervisorEvent)) WorkOrderSupervisorOption {
	return func(s *WorkOrderSupervisor) {
		s.onEvent = onEvent
	}
}

func (s *WorkOrderSupervisor) Run(ctx context.Context) error {
	if s == nil || s.runner == nil {
		return nil
	}
	restarts := 0
	for {
		err := s.runOnce(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			return nil
		}
		if s.maxRestarts > 0 && restarts >= s.maxRestarts {
			s.emit(WorkOrderSupervisorEvent{Kind: "stopped", RestartCount: restarts, Error: err.Error()})
			return err
		}
		restarts++
		s.emit(WorkOrderSupervisorEvent{Kind: "restarting", RestartCount: restarts, Error: err.Error()})
		if !sleepOrCancel(ctx, s.restartBackoff) {
			return ctx.Err()
		}
	}
}

func (s *WorkOrderSupervisor) runOnce(ctx context.Context) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("work order daemon panic: %v", recovered)
		}
	}()
	return s.runner.Run(ctx)
}

func (s *WorkOrderSupervisor) emit(event WorkOrderSupervisorEvent) {
	if s.onEvent != nil {
		s.onEvent(event)
	}
}

func sleepOrCancel(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
