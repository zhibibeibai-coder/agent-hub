package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestSandboxWorkerProvisionAcquiresAndReleasesSandbox(t *testing.T) {
	runtime := &provisionSandboxRuntime{}
	worker := NewSandboxWorker("sandbox-provision", nil, SandboxConfig{})
	worker.runtime = runtime

	evidence, err := worker.ProvisionSandboxWorker(context.Background())

	if err != nil {
		t.Fatalf("ProvisionSandboxWorker returned error: %v", err)
	}
	if evidence.SandboxID != "provision-1" {
		t.Fatalf("expected provision sandbox id, got %#v", evidence)
	}
	if runtime.created != 1 || runtime.destroyed != 1 || runtime.active != 0 {
		t.Fatalf("expected acquire/release lifecycle, created=%d destroyed=%d active=%d", runtime.created, runtime.destroyed, runtime.active)
	}
}

func TestSandboxWorkerProvisionFailsBeforeHeartbeatEvidenceWhenAcquireFails(t *testing.T) {
	runtime := &provisionSandboxRuntime{acquireErr: errors.New("no more resource")}
	worker := NewSandboxWorker("sandbox-provision", nil, SandboxConfig{})
	worker.runtime = runtime

	_, err := worker.ProvisionSandboxWorker(context.Background())

	if err == nil || !strings.Contains(err.Error(), "sandbox provision acquire failed") {
		t.Fatalf("expected acquire failure, got %v", err)
	}
	if runtime.destroyed != 0 || runtime.active != 0 {
		t.Fatalf("failed acquire must not release a missing handle, destroyed=%d active=%d", runtime.destroyed, runtime.active)
	}
}

type provisionSandboxRuntime struct {
	created    int64
	destroyed  int64
	active     int64
	acquireErr error
}

func (r *provisionSandboxRuntime) Acquire(ctx context.Context) (sandboxSession, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r.acquireErr != nil {
		return nil, r.acquireErr
	}
	r.created++
	r.active++
	return provisionSandboxSession{id: "provision-1"}, nil
}

func (r *provisionSandboxRuntime) Release(handle sandboxSession) {
	r.active--
	r.destroyed++
}

func (r *provisionSandboxRuntime) HealthCheck(ctx context.Context) error { return ctx.Err() }

func (r *provisionSandboxRuntime) Stats() map[string]any {
	return map[string]any{
		"created":   r.created,
		"destroyed": r.destroyed,
		"active":    r.active,
	}
}

type provisionSandboxSession struct {
	id string
}

func (s provisionSandboxSession) SandboxID() string { return s.id }

func (s provisionSandboxSession) Execute(context.Context, string, []string) (string, error) {
	return "", nil
}

func (s provisionSandboxSession) UploadWorkspace(context.Context, string, string) error {
	return nil
}

func (s provisionSandboxSession) DownloadWorkspace(context.Context, string, string) error {
	return nil
}
