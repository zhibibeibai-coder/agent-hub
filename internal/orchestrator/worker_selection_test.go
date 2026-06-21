package orchestrator

import (
	"context"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type backendAwareTestWorker struct {
	name    string
	backend types.BackendType
}

func (w backendAwareTestWorker) Name() string { return w.name }

func (w backendAwareTestWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == w.backend
}

func (w backendAwareTestWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	return types.Result{TaskID: spec.TaskID, Backend: w.backend}, nil
}

type legacyBackendBlindWorker struct {
	name string
}

func (w legacyBackendBlindWorker) Name() string { return w.name }

func (w legacyBackendBlindWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	return types.Result{TaskID: spec.TaskID}, nil
}

func TestDAGEnginePickWorkerPrefersDeclaredBackendMatch(t *testing.T) {
	engine := NewDAGEngine()
	engine.RegisterWorker(backendAwareTestWorker{name: "goroutine-worker", backend: types.BackendGoroutine})
	engine.RegisterWorker(backendAwareTestWorker{name: "sandbox-worker", backend: types.BackendSandbox})

	worker := engine.pickWorker(types.ExecutionSpec{Backend: types.BackendSandbox})
	if worker == nil || worker.Name() != "sandbox-worker" {
		t.Fatalf("expected sandbox worker for sandbox backend, got %#v", worker)
	}

	worker = engine.pickWorker(types.ExecutionSpec{Backend: types.BackendGoroutine})
	if worker == nil || worker.Name() != "goroutine-worker" {
		t.Fatalf("expected goroutine worker for goroutine backend, got %#v", worker)
	}
}

func TestDAGEnginePickWorkerReturnsNilWhenDeclaredBackendsDoNotMatch(t *testing.T) {
	engine := NewDAGEngine()
	engine.RegisterWorker(backendAwareTestWorker{name: "goroutine-worker", backend: types.BackendGoroutine})

	worker := engine.pickWorker(types.ExecutionSpec{Backend: types.BackendSandbox})
	if worker != nil {
		t.Fatalf("expected no worker for unsupported sandbox backend, got %s", worker.Name())
	}
}

func TestDAGEnginePickWorkerDoesNotUseBackendBlindWorkerForExplicitBackend(t *testing.T) {
	engine := NewDAGEngine()
	engine.RegisterWorker(legacyBackendBlindWorker{name: "legacy"})

	worker := engine.pickWorker(types.ExecutionSpec{Backend: types.BackendSandbox})
	if worker != nil {
		t.Fatalf("explicit sandbox backend must require declared support, got %s", worker.Name())
	}

	worker = engine.pickWorker(types.ExecutionSpec{})
	if worker == nil || worker.Name() != "legacy" {
		t.Fatalf("empty backend may still use legacy worker, got %#v", worker)
	}
}
