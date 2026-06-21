package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerProcessTaskState string

const (
	WorkerProcessTaskPending   WorkerProcessTaskState = "pending"
	WorkerProcessTaskClaimed   WorkerProcessTaskState = "claimed"
	WorkerProcessTaskSucceeded WorkerProcessTaskState = "succeeded"
	WorkerProcessTaskFailed    WorkerProcessTaskState = "failed"
)

type WorkerProcessTaskRecord struct {
	ID             string                      `json:"id"`
	State          WorkerProcessTaskState      `json:"state"`
	WorkerName     string                      `json:"worker_name,omitempty"`
	ClaimAttempt   int                         `json:"claim_attempt,omitempty"`
	Spec           types.ExecutionSpec         `json:"spec"`
	Envelope       WorkerProcessTaskEnvelope   `json:"envelope"`
	ResultEnvelope WorkerProcessResultEnvelope `json:"result_envelope,omitempty"`
	Result         types.Result                `json:"result,omitempty"`
	Error          string                      `json:"error,omitempty"`
	CreatedAt      time.Time                   `json:"created_at"`
	ClaimedAt      *time.Time                  `json:"claimed_at,omitempty"`
	FinishedAt     *time.Time                  `json:"finished_at,omitempty"`
}

type workerProcessQueueFile struct {
	Tasks []WorkerProcessTaskRecord `json:"tasks"`
}

type FileWorkerProcessQueue struct {
	path         string
	mu           sync.Mutex
	clock        func() time.Time
	claimTimeout time.Duration
}

func NewFileWorkerProcessQueue(path string) *FileWorkerProcessQueue {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	return &FileWorkerProcessQueue{path: path, clock: time.Now}
}

func (q *FileWorkerProcessQueue) WithClock(clock func() time.Time) *FileWorkerProcessQueue {
	if q == nil {
		return nil
	}
	clone := *q
	clone.mu = sync.Mutex{}
	if clock != nil {
		clone.clock = clock
	}
	return &clone
}

func (q *FileWorkerProcessQueue) WithClaimTimeout(timeout time.Duration) *FileWorkerProcessQueue {
	if q == nil {
		return nil
	}
	clone := *q
	clone.mu = sync.Mutex{}
	clone.claimTimeout = timeout
	return &clone
}

func (q *FileWorkerProcessQueue) Enqueue(ctx context.Context, spec types.ExecutionSpec) error {
	if q == nil {
		return nil
	}
	envelope := NewWorkerProcessTaskEnvelope(spec)
	if err := ValidateWorkerProcessTaskEnvelope(envelope); err != nil {
		return err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	doc, err := q.loadLocked(ctx)
	if err != nil {
		return err
	}
	for _, task := range doc.Tasks {
		if task.ID == spec.TaskID && (task.State == WorkerProcessTaskPending || task.State == WorkerProcessTaskClaimed) {
			return nil
		}
	}
	doc.Tasks = append(doc.Tasks, WorkerProcessTaskRecord{
		ID:        spec.TaskID,
		State:     WorkerProcessTaskPending,
		Spec:      sanitizeWorkerProcessSpecForPersistence(spec),
		Envelope:  envelope,
		CreatedAt: q.now(),
	})
	return q.writeLocked(ctx, doc)
}

func (q *FileWorkerProcessQueue) Claim(ctx context.Context, workerName string) (WorkerProcessTaskRecord, bool, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	doc, err := q.loadLocked(ctx)
	if err != nil {
		return WorkerProcessTaskRecord{}, false, err
	}
	now := q.now()
	if q.reclaimExpiredClaimsLocked(&doc, now) > 0 {
		if err := q.writeLocked(ctx, doc); err != nil {
			return WorkerProcessTaskRecord{}, false, err
		}
	}
	for i := range doc.Tasks {
		if doc.Tasks[i].State != WorkerProcessTaskPending {
			continue
		}
		doc.Tasks[i].State = WorkerProcessTaskClaimed
		doc.Tasks[i].WorkerName = workerName
		doc.Tasks[i].ClaimAttempt++
		doc.Tasks[i].ClaimedAt = timePtr(now)
		if err := q.writeLocked(ctx, doc); err != nil {
			return WorkerProcessTaskRecord{}, false, err
		}
		return doc.Tasks[i], true, nil
	}
	return WorkerProcessTaskRecord{}, false, nil
}

func (q *FileWorkerProcessQueue) Complete(ctx context.Context, taskID string, res types.Result, runErr error) error {
	return q.CompleteClaim(ctx, taskID, 0, res, runErr)
}

func (q *FileWorkerProcessQueue) CompleteClaim(ctx context.Context, taskID string, claimAttempt int, res types.Result, runErr error) error {
	envelope := NewWorkerProcessResultEnvelope(res)
	if runErr != nil && envelope.Status == "succeeded" {
		envelope.Status = "failed"
	}
	validationErr := ValidateWorkerProcessResultEnvelope(envelope)
	q.mu.Lock()
	defer q.mu.Unlock()
	doc, err := q.loadLocked(ctx)
	if err != nil {
		return err
	}
	for i := range doc.Tasks {
		if doc.Tasks[i].ID != taskID || doc.Tasks[i].State != WorkerProcessTaskClaimed {
			continue
		}
		if claimAttempt > 0 && doc.Tasks[i].ClaimAttempt != claimAttempt {
			return fmt.Errorf("stale worker process claim for task %q attempt %d", taskID, claimAttempt)
		}
		now := q.now()
		doc.Tasks[i].Result = sanitizeWorkerProcessResultForPersistence(res)
		doc.Tasks[i].ResultEnvelope = envelope
		doc.Tasks[i].FinishedAt = timePtr(now)
		if runErr != nil || validationErr != nil {
			doc.Tasks[i].State = WorkerProcessTaskFailed
			doc.Tasks[i].Error = joinedErrorText(runErr, validationErr)
		} else {
			doc.Tasks[i].State = WorkerProcessTaskSucceeded
		}
		if writeErr := q.writeLocked(ctx, doc); writeErr != nil {
			return writeErr
		}
		if runErr != nil {
			return runErr
		}
		return validationErr
	}
	return fmt.Errorf("claimed worker process task %q not found", taskID)
}

func RunOneWorkerProcessTask(ctx context.Context, q *FileWorkerProcessQueue, worker orchestrator.Worker) (bool, error) {
	if q == nil || worker == nil {
		return false, nil
	}
	record, ok, err := q.Claim(ctx, worker.Name())
	if err != nil || !ok {
		return ok, err
	}
	res, runErr := NewWorkerProcessContractWorker(worker).Execute(ctx, record.Spec)
	return true, q.CompleteClaim(context.WithoutCancel(ctx), record.ID, record.ClaimAttempt, res, runErr)
}

func (q *FileWorkerProcessQueue) ReclaimExpiredClaims(ctx context.Context) (int, error) {
	if q == nil {
		return 0, nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	doc, err := q.loadLocked(ctx)
	if err != nil {
		return 0, err
	}
	count := q.reclaimExpiredClaimsLocked(&doc, q.now())
	if count == 0 {
		return 0, nil
	}
	return count, q.writeLocked(ctx, doc)
}

func (q *FileWorkerProcessQueue) Records(ctx context.Context) ([]WorkerProcessTaskRecord, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	doc, err := q.loadLocked(ctx)
	if err != nil {
		return nil, err
	}
	return cloneWorkerProcessTaskRecords(doc.Tasks), nil
}

func (q *FileWorkerProcessQueue) loadLocked(ctx context.Context) (workerProcessQueueFile, error) {
	if err := ctx.Err(); err != nil {
		return workerProcessQueueFile{}, err
	}
	data, err := os.ReadFile(q.path)
	if err != nil {
		if os.IsNotExist(err) {
			return workerProcessQueueFile{}, nil
		}
		return workerProcessQueueFile{}, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return workerProcessQueueFile{}, nil
	}
	var doc workerProcessQueueFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return workerProcessQueueFile{}, fmt.Errorf("parse worker process queue: %w", err)
	}
	return doc, nil
}

func (q *FileWorkerProcessQueue) writeLocked(ctx context.Context, doc workerProcessQueueFile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(q.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(q.path, data, 0o644)
}

func (q *FileWorkerProcessQueue) now() time.Time {
	if q.clock == nil {
		return time.Now().UTC()
	}
	return q.clock().UTC()
}

func (q *FileWorkerProcessQueue) reclaimExpiredClaimsLocked(doc *workerProcessQueueFile, now time.Time) int {
	if q.claimTimeout <= 0 || doc == nil {
		return 0
	}
	reclaimed := 0
	for i := range doc.Tasks {
		task := &doc.Tasks[i]
		if task.State != WorkerProcessTaskClaimed || task.ClaimedAt == nil {
			continue
		}
		if now.Sub(task.ClaimedAt.UTC()) <= q.claimTimeout {
			continue
		}
		task.State = WorkerProcessTaskPending
		task.WorkerName = ""
		task.ClaimedAt = nil
		task.Error = "reclaimed expired worker process claim"
		reclaimed++
	}
	return reclaimed
}

func joinedErrorText(runErr, validationErr error) string {
	var parts []string
	if runErr != nil {
		parts = append(parts, runErr.Error())
	}
	if validationErr != nil {
		parts = append(parts, validationErr.Error())
	}
	return strings.Join(parts, "; ")
}
