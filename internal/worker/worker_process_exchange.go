package worker

import (
	"context"
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerProcessClaimRequest struct {
	WorkerName string `json:"worker_name"`
}

type WorkerProcessClaimResponse struct {
	OK           bool                      `json:"ok"`
	Record       WorkerProcessTaskRecord   `json:"record,omitempty"`
	Envelope     WorkerProcessTaskEnvelope `json:"envelope,omitempty"`
	ClaimAttempt int                       `json:"claim_attempt,omitempty"`
}

type WorkerProcessCompleteRequest struct {
	TaskID       string       `json:"task_id"`
	ClaimAttempt int          `json:"claim_attempt"`
	Result       types.Result `json:"result"`
	Error        string       `json:"error,omitempty"`
}

type WorkerProcessTaskExchange interface {
	Claim(context.Context, WorkerProcessClaimRequest) (WorkerProcessClaimResponse, error)
	Complete(context.Context, WorkerProcessCompleteRequest) error
}

type FileWorkerProcessExchange struct {
	Queue *FileWorkerProcessQueue
}

func NewFileWorkerProcessExchange(queue *FileWorkerProcessQueue) *FileWorkerProcessExchange {
	return &FileWorkerProcessExchange{Queue: queue}
}

func (x *FileWorkerProcessExchange) Claim(ctx context.Context, req WorkerProcessClaimRequest) (WorkerProcessClaimResponse, error) {
	if x == nil || x.Queue == nil {
		return WorkerProcessClaimResponse{}, fmt.Errorf("worker process exchange requires queue")
	}
	workerName := strings.TrimSpace(req.WorkerName)
	if workerName == "" {
		return WorkerProcessClaimResponse{}, fmt.Errorf("worker process claim requires worker_name")
	}
	record, ok, err := x.Queue.Claim(ctx, workerName)
	if err != nil || !ok {
		return WorkerProcessClaimResponse{OK: ok}, err
	}
	cloned := cloneWorkerProcessTaskRecords([]WorkerProcessTaskRecord{record})[0]
	return WorkerProcessClaimResponse{
		OK:           true,
		Record:       cloned,
		Envelope:     cloned.Envelope,
		ClaimAttempt: cloned.ClaimAttempt,
	}, nil
}

func (x *FileWorkerProcessExchange) Complete(ctx context.Context, req WorkerProcessCompleteRequest) error {
	if x == nil || x.Queue == nil {
		return fmt.Errorf("worker process exchange requires queue")
	}
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return fmt.Errorf("worker process completion requires task_id")
	}
	var runErr error
	if text := strings.TrimSpace(req.Error); text != "" {
		runErr = fmt.Errorf("%s", text)
	}
	return x.Queue.CompleteClaim(ctx, taskID, req.ClaimAttempt, req.Result, runErr)
}
