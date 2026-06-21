package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestRunWorkerProcessDaemonCLIOnceProcessesQueuedTask(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "queue.json")
	queue := worker.NewFileWorkerProcessQueue(queuePath)
	spec := validCLIWorkerProcessSpec(filepath.Join(dir, "artifacts"))
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}

	err := runWorkerProcessDaemonCLI(context.Background(), workerProcessDaemonOptions{
		QueuePath:    queuePath,
		RegistryPath: filepath.Join(dir, "registry.json"),
		StatusPath:   filepath.Join(dir, "status.json"),
		WorkerName:   "cli-worker",
		Backend:      string(types.BackendSandbox),
		Once:         true,
	})

	if err != nil {
		t.Fatalf("runWorkerProcessDaemonCLI returned error: %v", err)
	}
	records, err := queue.Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].State != worker.WorkerProcessTaskSucceeded {
		t.Fatalf("expected succeeded task, got %#v", records)
	}
	if records[0].ResultEnvelope.LogRef.Ref == "" || records[0].ResultEnvelope.ArtifactRefs["result.txt"].Ref == "" {
		t.Fatalf("expected result and log refs, got %#v", records[0].ResultEnvelope)
	}
	status := readCLIWorkerProcessStatus(t, filepath.Join(dir, "status.json"))
	if status.WorkerName != "cli-worker" || status.Readiness != "ready" || status.Health != "healthy" {
		t.Fatalf("unexpected daemon status: %#v", status)
	}
	registryData, err := os.ReadFile(filepath.Join(dir, "registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(registryData) {
		t.Fatalf("registry is not json: %s", registryData)
	}
}

func TestRunWorkerProcessDaemonCLILoopProcessesMultipleTasksAndRetires(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "queue.json")
	queue := worker.NewFileWorkerProcessQueue(queuePath)
	first := validCLIWorkerProcessSpec(filepath.Join(dir, "artifacts", "first"))
	second := validCLIWorkerProcessSpec(filepath.Join(dir, "artifacts", "second"))
	second.TaskID = "task-cli-2"
	second.NodeID = "node-cli-2"
	second.Input = "second task"
	second.Goal = "write second artifact"
	second.ArtifactNamespace = "cli-second"
	second.Task.ID = second.TaskID
	second.Task.Input = second.Input
	second.Task.Goal = second.Goal
	for _, spec := range []types.ExecutionSpec{first, second} {
		if err := queue.Enqueue(context.Background(), spec); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	statusPath := filepath.Join(dir, "status.json")
	go func() {
		errCh <- runWorkerProcessDaemonCLI(ctx, workerProcessDaemonOptions{
			QueuePath:    queuePath,
			RegistryPath: filepath.Join(dir, "registry.json"),
			StatusPath:   statusPath,
			WorkerName:   "cli-worker-loop",
			Backend:      string(types.BackendSandbox),
			Poll:         time.Millisecond,
		})
	}()
	waitForCLIWorkerProcessTasks(t, queue, 2)
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("daemon loop returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon loop did not exit after cancellation")
	}
	status := readCLIWorkerProcessStatus(t, statusPath)
	if status.WorkerName != "cli-worker-loop" || status.Readiness != "retired" || status.Health != "healthy" {
		t.Fatalf("expected retired healthy status after loop shutdown, got %#v", status)
	}
	records, err := queue.Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var completed []string
	for _, record := range records {
		if record.State == worker.WorkerProcessTaskSucceeded {
			completed = append(completed, record.ID)
		}
	}
	sort.Strings(completed)
	if got := strings.Join(completed, ","); got != "task-cli-1,task-cli-2" {
		t.Fatalf("expected both tasks completed, got %q from %#v", got, records)
	}
}

func TestWorkerProcessLaunchRequestFeedsDaemonLoopAndRetires(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	queuePath := filepath.Join(dir, "queue.json")
	registryPath := filepath.Join(dir, "registry.json")
	statusPath := filepath.Join(dir, "status.json")
	req := worker.WorkerLaunchRequest{
		ID:                   "req-cli-worker-process",
		Reason:               "execute local worker-process task",
		TaskID:               "task-worker-process-cli",
		NodeID:               "node-worker-process-cli",
		Backend:              types.BackendSandbox,
		AgentRole:            "coder",
		ModelOverride:        "local",
		SessionID:            "session-worker-process-cli",
		InputCheckpointID:    "ckpt-worker-process-cli",
		WorkspaceSnapshotRef: "file:/snapshots/session-worker-process-cli",
		WorkspaceDir:         dir,
		SandboxTemplate:      "tpl-local-worker-process",
		RequireSandbox:       true,
		CreatedAt:            time.Now().UTC(),
	}
	if err := worker.NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	launcher := worker.NewWorkerProcessLauncher(queuePath, registryPath, statusPath)
	controller := worker.NewWorkerLaunchController(requestPath, time.Millisecond, launcher)
	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	launchedStatus := readCLIWorkerProcessStatus(t, statusPath)
	if launchedStatus.Health != "healthy" || launchedStatus.Readiness != "ready" || launchedStatus.WorkerName == "" {
		t.Fatalf("expected launched worker-process status, got %#v", launchedStatus)
	}
	queue := worker.NewFileWorkerProcessQueue(queuePath)
	records, err := queue.Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].State != worker.WorkerProcessTaskPending ||
		records[0].Spec.WorkspaceSnapshotRef != req.WorkspaceSnapshotRef {
		t.Fatalf("expected one pending launched task with snapshot ref, got %#v", records)
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- runWorkerProcessDaemonCLI(ctx, workerProcessDaemonOptions{
			QueuePath:    queuePath,
			RegistryPath: registryPath,
			StatusPath:   statusPath,
			WorkerName:   launchedStatus.WorkerName,
			Backend:      string(types.BackendSandbox),
			Poll:         time.Millisecond,
		})
	}()
	waitForCLIWorkerProcessTasks(t, queue, 1)
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("daemon loop returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon loop did not exit after cancellation")
	}
	records, err = queue.Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if records[0].State != worker.WorkerProcessTaskSucceeded ||
		records[0].WorkerName != launchedStatus.WorkerName ||
		records[0].ResultEnvelope.LogRef.Ref == "" ||
		records[0].ResultEnvelope.ArtifactRefs["result.txt"].Ref == "" {
		t.Fatalf("expected launched task to succeed with artifact/log refs, got %#v", records[0])
	}
	retiredStatus := readCLIWorkerProcessStatus(t, statusPath)
	if retiredStatus.WorkerName != launchedStatus.WorkerName ||
		retiredStatus.Health != "healthy" ||
		retiredStatus.Readiness != "retired" {
		t.Fatalf("expected launched daemon to retire, got %#v", retiredStatus)
	}
}

func TestRunWorkerProcessDaemonCLIRejectsUnsupportedBackend(t *testing.T) {
	err := runWorkerProcessDaemonCLI(context.Background(), workerProcessDaemonOptions{
		QueuePath: filepath.Join(t.TempDir(), "queue.json"),
		Backend:   "cloud",
		Once:      true,
	})
	if err == nil {
		t.Fatal("expected unsupported backend error")
	}
}

func waitForCLIWorkerProcessTasks(t *testing.T, queue *worker.FileWorkerProcessQueue, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		records, err := queue.Records(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		done := 0
		for _, record := range records {
			if record.State == worker.WorkerProcessTaskSucceeded {
				done++
			}
		}
		if done >= want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	records, _ := queue.Records(context.Background())
	t.Fatalf("timed out waiting for %d completed worker-process tasks, got %#v", want, records)
}

func validCLIWorkerProcessSpec(artifactDir string) types.ExecutionSpec {
	return types.ExecutionSpec{
		TaskID:               "task-cli-1",
		NodeID:               "node-cli",
		Goal:                 "write artifact",
		Input:                "hello from worker process",
		InputCheckpointID:    "ckpt-cli",
		InputSessionID:       "session-cli",
		WorkspaceSnapshotRef: "file:/snapshots/session-cli",
		ArtifactDir:          artifactDir,
		ArtifactNamespace:    "cli",
		Backend:              types.BackendSandbox,
		Task: types.Task{
			ID:    "task-cli-1",
			Goal:  "write artifact",
			Input: "hello from worker process",
			Agent: types.AgentSpec{Name: "cli-agent", Role: "worker"},
		},
		Agent: types.AgentSpec{Name: "cli-agent", Role: "worker"},
	}
}

func readCLIWorkerProcessStatus(t *testing.T, path string) worker.WorkerProcessDaemonStatus {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var status worker.WorkerProcessDaemonStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatal(err)
	}
	return status
}
