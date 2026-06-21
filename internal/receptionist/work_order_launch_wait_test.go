package receptionist

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestWorkOrderRunnerLaunchWaitRegistersWorkerAndCompletesTask(t *testing.T) {
	dir := t.TempDir()
	workspace := filepath.Join(dir, "workspace")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "seed.txt"), []byte("seed"), 0o644); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workspace); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Fatalf("restore cwd: %v", err)
		}
	})

	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	now := time.Date(2026, 6, 9, 13, 0, 0, 0, time.UTC)

	pool := worker.NewPool(nil, worker.PoolConfig{
		Size:           1,
		LaunchRequests: worker.NewJSONLWorkerLaunchRequestStore(requestPath),
		LaunchWait:     800 * time.Millisecond,
		HarnessResolver: func(role string) harness.Harness {
			return workOrderLaunchHarness{}
		},
	})
	registry := worker.NewRegistry(llm.NewClient(llm.Config{}), worker.RegistryConfig{BackendPolicy: "goroutine_only"})
	lifecycle := worker.NewWorkerLifecycleController(pool, registry)
	launcher := worker.NewRegistryHeartbeatLauncher(registryPath).WithClock(func() time.Time {
		return now
	})
	launchController := worker.NewWorkerLaunchController(requestPath, 0, launcher)
	registrationController := worker.NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, worker.WithWorkerRegistrationClock(func() time.Time {
		return now
	}))

	controllerCtx, cancelControllers := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-controllerCtx.Done():
				return
			default:
				_ = launchController.Refresh(controllerCtx)
				_ = registrationController.Refresh(controllerCtx)
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()
	t.Cleanup(func() {
		cancelControllers()
		wg.Wait()
	})

	engine := orchestrator.NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(pool)
	hub := orchestrator.NewHub(workOrderLaunchCoordinator{}, engine)
	store := NewWorkOrderStore("")
	goal := "launch-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	task := store.Create(goal, workspace, RouteDecision{TaskType: "software-development", Route: "hub:auto"})
	runner := NewWorkOrderRunner(store, hub, llm.NewClient(llm.Config{}), WithWorkOrderHeartbeatInterval(time.Hour))

	if err := runner.Run(context.Background(), task.ID); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	completed, ok := store.Get(task.ID)
	if !ok || completed.Status != "completed" {
		t.Fatalf("expected completed task, got ok=%v task=%#v", ok, completed)
	}
	if completed.Result == nil || completed.Result.NodeOutput["code"] != "work order launched worker for lean-model" {
		t.Fatalf("expected launched-worker DAG result on work order, got %#v", completed.Result)
	}
	if completed.NodeBackends["code"] != types.BackendGoroutine {
		t.Fatalf("expected goroutine backend recorded, got %#v", completed.NodeBackends)
	}
	workers := pool.Workers()
	if len(workers) != 1 || !strings.HasPrefix(workers[0].Name(), "launch-code-goroutine") {
		t.Fatalf("expected launch heartbeat to register runnable worker, got %#v", workers)
	}
}

func TestWorkOrderRunnerLaunchFailureExplanationIncludesRequestID(t *testing.T) {
	dir := t.TempDir()
	workspace := filepath.Join(dir, "workspace")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	pool := worker.NewPool(nil, worker.PoolConfig{
		Size:           1,
		LaunchRequests: worker.NewJSONLWorkerLaunchRequestStore(requestPath),
		LaunchWait:     10 * time.Millisecond,
	})
	engine := orchestrator.NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(pool)
	hub := orchestrator.NewHub(workOrderLaunchCoordinator{}, engine)
	store := NewWorkOrderStore("")
	task := store.Create("launch worker but leave request pending", workspace, RouteDecision{TaskType: "software-development", Route: "hub:auto"})
	runner := NewWorkOrderRunner(store, hub, llm.NewClient(llm.Config{}), WithWorkOrderHeartbeatInterval(time.Hour))

	err := runner.Run(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("DAG run should persist recorded node errors instead of returning runner error, got %v", err)
	}
	stored, ok := store.Get(task.ID)
	if !ok || stored.Status != "completed" || stored.Result == nil || len(stored.Result.Errors) == 0 {
		t.Fatalf("expected completed task with recorded launch error, ok=%v task=%#v", ok, stored)
	}
	requests, err := readLaunchRequestsForTest(requestPath)
	if err != nil {
		t.Fatalf("read launch requests: %v", err)
	}
	if len(requests) == 0 || requests[len(requests)-1].ID == "" {
		t.Fatalf("expected recorded launch requests, got %#v", requests)
	}
	visibleRequestID := launchRequestIDFromText(strings.Join(stored.Result.Errors, "\n"))
	if visibleRequestID == "" {
		t.Fatalf("recorded errors should expose a launch request id, got %#v", stored.Result.Errors)
	}
	if !hasLaunchRequestID(requests, visibleRequestID) {
		t.Fatalf("visible launch request id %q should exist in recorded launch requests %#v", visibleRequestID, requests)
	}
	explanation := RenderWorkOrderAnswer(stored, DeskActionExplainTask)
	if !strings.Contains(explanation, "launch_request="+visibleRequestID) {
		t.Fatalf("why-did-task-stop explanation should include launch request id, got:\n%s", explanation)
	}
	if !strings.Contains(explanation, "completed with recorded errors") {
		t.Fatalf("explanation should not call error-bearing run successful, got:\n%s", explanation)
	}
}

type workOrderLaunchCoordinator struct{}

func (workOrderLaunchCoordinator) Decompose(ctx context.Context, goal string) (*types.DAG, error) {
	return &types.DAG{
		Name: "work-order-launch-wait",
		Nodes: []*types.Node{{
			ID: "code",
			Task: types.Task{
				ID:   "code",
				Goal: goal,
				Agent: types.AgentSpec{
					Name:  "coder",
					Role:  "coder",
					Model: "lean-model",
				},
			},
		}},
	}, nil
}

func (workOrderLaunchCoordinator) Roster() []types.AgentSpec {
	return []types.AgentSpec{{Name: "coder", Role: "coder", Model: "lean-model"}}
}

type workOrderLaunchHarness struct{}

func (workOrderLaunchHarness) Name() string { return "work-order-launch-harness" }

func (workOrderLaunchHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	if err := ctx.Err(); err != nil {
		return harness.Output{}, err
	}
	return harness.Output{
		Content:    "work order launched worker for " + env.Model,
		Model:      env.Model,
		TokensUsed: 11,
	}, nil
}

func readLaunchRequestsForTest(path string) ([]worker.WorkerLaunchRequest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var requests []worker.WorkerLaunchRequest
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var req worker.WorkerLaunchRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			return nil, err
		}
		requests = append(requests, req)
	}
	return requests, nil
}

func launchRequestIDFromText(text string) string {
	const marker = "launch_request="
	start := strings.Index(text, marker)
	if start < 0 {
		return ""
	}
	rest := text[start+len(marker):]
	end := strings.IndexAny(rest, " \n\t)")
	if end < 0 {
		return rest
	}
	return rest[:end]
}

func hasLaunchRequestID(requests []worker.WorkerLaunchRequest, id string) bool {
	for _, req := range requests {
		if req.ID == id {
			return true
		}
	}
	return false
}
