package worker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerProcessQueuePersistsVaultRefsButRedactsRawSecrets(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "tasks.json")
	artifactDir := filepath.Join(dir, "artifacts")
	queue := NewFileWorkerProcessQueue(queuePath)
	rawSecret := "raw-secret-token-1234567890"
	spec := validWorkerProcessExecutionSpec()
	spec.Goal = "use " + rawSecret
	spec.Input = "token=" + rawSecret
	spec.ArtifactDir = artifactDir
	spec.ArtifactNamespace = "task-1"
	spec.Task = types.Task{
		ID:    spec.TaskID,
		Goal:  "task goal " + rawSecret,
		Input: "task input " + rawSecret,
		Agent: types.AgentSpec{MCPServers: []types.MCPServerBinding{{
			Name: "repo",
			Env: map[string]string{
				"TOKEN":    rawSecret,
				"VAULTREF": "vault://task-1/github-token",
			},
			Enabled: true,
		}}},
	}
	spec.Agent = spec.Task.Agent
	spec.MCPServers = []types.MCPServerBinding{{
		Name: "repo",
		Env: map[string]string{
			"API_TOKEN": rawSecret,
			"SAFE_REF":  "vault://task-1/github-token",
			"PLAIN":     "not-secret",
		},
		Enabled: true,
	}}

	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	assertFileDoesNotContain(t, queuePath, rawSecret)
	assertFileContains(t, queuePath, "vault://task-1/github-token")
	assertFileContains(t, queuePath, workerProcessRedactedValue)

	ran, err := RunOneWorkerProcessTask(context.Background(), queue, NewLocalWorkerProcessWorker("local", types.BackendSandbox))
	if err != nil {
		t.Fatalf("RunOneWorkerProcessTask returned error: %v", err)
	}
	if !ran {
		t.Fatal("expected queued worker-process task to run")
	}
	assertFileDoesNotContain(t, queuePath, rawSecret)
	assertFileDoesNotContain(t, filepath.Join(artifactDir, "result.txt"), rawSecret)
	assertFileContains(t, filepath.Join(artifactDir, "result.txt"), workerProcessRedactedValue)
	assertFileDoesNotContain(t, filepath.Join(artifactDir, WorkerProcessLogArtifactName), rawSecret)
}

func assertFileContains(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), want) {
		t.Fatalf("%s should contain %q, got:\n%s", path, want, string(data))
	}
}

func assertFileDoesNotContain(t *testing.T, path, unwanted string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), unwanted) {
		t.Fatalf("%s leaked %q:\n%s", path, unwanted, string(data))
	}
}
