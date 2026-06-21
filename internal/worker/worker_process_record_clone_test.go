package worker

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestFileWorkerProcessQueueRecordsReturnsIsolatedSnapshot(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	spec.MemoryIDs = []string{"mem-original"}
	spec.Skills = []types.SkillBinding{{Name: "skill-a", Config: map[string]any{"mode": "safe"}, Enabled: true}}
	spec.MCPServers = []types.MCPServerBinding{{Name: "mcp-a", Args: []string{"--safe"}, Env: map[string]string{"TOKEN": "vault://worker/token"}, Enabled: true}}
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	if ran, err := RunOneWorkerProcessTask(context.Background(), queue, &contractStubWorker{result: completeWorkerProcessResult()}); !ran || err != nil {
		t.Fatalf("run task: ran=%v err=%v", ran, err)
	}

	records := mustWorkerProcessRecords(t, queue)
	records[0].Spec.MemoryIDs[0] = "mem-mutated"
	records[0].Spec.Skills[0].Config["mode"] = "mutated"
	records[0].Spec.MCPServers[0].Args[0] = "--mutated"
	records[0].Spec.MCPServers[0].Env["TOKEN"] = "secret-leak"
	records[0].Result.ArtifactRefs["result.txt"] = types.ArtifactRef{}
	records[0].ResultEnvelope.ArtifactRefs["result.txt"] = types.ArtifactRef{}

	fresh := mustWorkerProcessRecords(t, queue)
	got := fresh[0]
	if got.Spec.MemoryIDs[0] != "mem-original" ||
		got.Spec.Skills[0].Config["mode"] != "safe" ||
		got.Spec.MCPServers[0].Args[0] != "--safe" ||
		got.Spec.MCPServers[0].Env["TOKEN"] != "vault://worker/token" {
		t.Fatalf("records snapshot mutation leaked into stored spec: %#v", got.Spec)
	}
	if got.Result.ArtifactRefs["result.txt"].Ref == "" ||
		got.ResultEnvelope.ArtifactRefs["result.txt"].Ref == "" {
		t.Fatalf("records snapshot mutation leaked into artifact refs: %#v", got)
	}
}
