package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type RemoteWorkerProcessLoop struct {
	Worker    orchestrator.Worker
	Exchange  WorkerProcessTaskExchange
	Heartbeat WorkerProcessHeartbeatSink
	Backend   types.BackendType
	Drain     func() bool
}

func (l RemoteWorkerProcessLoop) Run(ctx context.Context, pollInterval time.Duration) error {
	if err := l.validate(); err != nil {
		return err
	}
	if pollInterval <= 0 {
		pollInterval = time.Second
	}
	for {
		if err := ctx.Err(); err != nil {
			_ = l.writeHeartbeat(context.WithoutCancel(ctx), "healthy", "retired", nil)
			return err
		}
		if l.shouldDrain() {
			return l.writeHeartbeat(context.WithoutCancel(ctx), "healthy", "draining", nil)
		}
		_, _ = l.RunOnce(ctx)
		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}
}

func (l RemoteWorkerProcessLoop) RunOnce(ctx context.Context) (bool, error) {
	if err := l.validate(); err != nil {
		return false, err
	}
	if l.shouldDrain() {
		return false, l.writeHeartbeat(context.WithoutCancel(ctx), "healthy", "draining", nil)
	}
	if err := l.writeHeartbeat(context.WithoutCancel(ctx), "healthy", "ready", nil); err != nil {
		return false, err
	}
	claim, err := l.Exchange.Claim(ctx, WorkerProcessClaimRequest{WorkerName: l.Worker.Name()})
	if err != nil || !claim.OK {
		if err != nil {
			_ = l.writeHeartbeat(context.WithoutCancel(ctx), "unhealthy", "ready", err)
		}
		return claim.OK, err
	}
	if err := validateRemoteWorkerProcessClaim(claim); err != nil {
		completeErr := l.completeFailure(ctx, claim, err)
		if completeErr != nil {
			return true, fmt.Errorf("%w; complete invalid claim: %v", err, completeErr)
		}
		return true, err
	}
	res, runErr := NewWorkerProcessContractWorker(l.Worker).Execute(ctx, claim.Record.Spec)
	completeErr := l.Exchange.Complete(context.WithoutCancel(ctx), WorkerProcessCompleteRequest{
		TaskID:       claim.Record.ID,
		ClaimAttempt: claim.ClaimAttempt,
		Result:       res,
		Error:        errorText(runErr),
	})
	if completeErr != nil {
		_ = l.writeHeartbeat(context.WithoutCancel(ctx), "unhealthy", "ready", completeErr)
		return true, completeErr
	}
	if runErr != nil {
		_ = l.writeHeartbeat(context.WithoutCancel(ctx), "unhealthy", "ready", runErr)
		return true, runErr
	}
	_ = l.writeHeartbeat(context.WithoutCancel(ctx), "healthy", "ready", nil)
	return true, runErr
}

func (l RemoteWorkerProcessLoop) completeFailure(ctx context.Context, claim WorkerProcessClaimResponse, cause error) error {
	taskID := claim.Record.ID
	if taskID == "" {
		taskID = claim.Envelope.TaskID
	}
	if taskID == "" {
		return nil
	}
	return l.Exchange.Complete(context.WithoutCancel(ctx), WorkerProcessCompleteRequest{
		TaskID:       taskID,
		ClaimAttempt: claim.ClaimAttempt,
		Result: types.Result{
			TaskID:   taskID,
			Error:    cause.Error(),
			Duration: time.Nanosecond,
			Backend:  claim.Record.Spec.Backend,
		},
		Error: cause.Error(),
	})
}

func validateRemoteWorkerProcessClaim(claim WorkerProcessClaimResponse) error {
	if claim.ClaimAttempt <= 0 {
		return fmt.Errorf("remote worker process claim requires positive claim_attempt")
	}
	if err := ValidateWorkerProcessTaskEnvelope(claim.Envelope); err != nil {
		return err
	}
	if claim.Record.ID != claim.Envelope.TaskID {
		return fmt.Errorf("remote worker process claim task mismatch")
	}
	if claim.Record.ClaimAttempt != claim.ClaimAttempt {
		return fmt.Errorf("remote worker process claim attempt mismatch")
	}
	return nil
}

func (l RemoteWorkerProcessLoop) writeHeartbeat(ctx context.Context, health, readiness string, cause error) error {
	if l.Heartbeat == nil {
		return nil
	}
	return l.Heartbeat.Heartbeat(ctx, WorkerProcessHeartbeat{
		WorkerName: l.Worker.Name(),
		Backend:    l.backend(),
		Health:     health,
		Readiness:  readiness,
		LastError:  errorText(cause),
	})
}

func (l RemoteWorkerProcessLoop) backend() types.BackendType {
	if l.Backend != "" {
		return l.Backend
	}
	return types.BackendSandbox
}

func (l RemoteWorkerProcessLoop) shouldDrain() bool {
	return l.Drain != nil && l.Drain()
}

func (l RemoteWorkerProcessLoop) validate() error {
	if l.Worker == nil {
		return fmt.Errorf("remote worker process loop requires worker")
	}
	if l.Exchange == nil {
		return fmt.Errorf("remote worker process loop requires exchange")
	}
	return nil
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
