package harness

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type scriptedCommandRunner struct {
	calls   []string
	workDir string
	results map[string]CommandResult
	errors  map[string]error
}

func (r *scriptedCommandRunner) Run(ctx context.Context, command string, workDir string) (CommandResult, error) {
	r.calls = append(r.calls, command)
	r.workDir = workDir
	if err := r.errors[command]; err != nil {
		return r.results[command], err
	}
	if result, ok := r.results[command]; ok {
		return result, nil
	}
	return CommandResult{ExitCode: 0, Stdout: command + " ok"}, nil
}

func TestTestHarnessRunsBuildVetAndTest(t *testing.T) {
	runner := &scriptedCommandRunner{}
	h := NewTestHarness(nil)

	out, err := h.Run(context.Background(), Input{
		Task: types.Task{ID: "test-node", Input: "validate repository"},
	}, Env{
		Workspace:     "E:\\repo\\node-workspace",
		CommandRunner: runner,
		Capabilities:  Capabilities{ExecuteCommands: true, ReadFS: true},
	})
	if err != nil {
		t.Fatalf("TestHarness returned error: %v", err)
	}
	wantCalls := []string{"go build ./...", "go vet ./...", "go test ./..."}
	if !reflect.DeepEqual(runner.calls, wantCalls) {
		t.Fatalf("expected build/vet/test calls, got %#v", runner.calls)
	}
	if runner.workDir != "E:\\repo\\node-workspace" {
		t.Fatalf("expected runner to receive workspace, got %q", runner.workDir)
	}
	for _, want := range []string{"## Build", "## Vet", "## Test", "go test ./..."} {
		if !strings.Contains(out.Content, want) {
			t.Fatalf("expected output to include %q, got:\n%s", want, out.Content)
		}
	}
}

func TestTestHarnessFailsWhenGoTestFails(t *testing.T) {
	runner := &scriptedCommandRunner{
		results: map[string]CommandResult{
			"go test ./...": {ExitCode: 1, Stdout: "FAIL ./pkg"},
		},
	}
	h := NewTestHarness(nil)

	out, err := h.Run(context.Background(), Input{
		Task: types.Task{ID: "test-node"},
	}, Env{
		CommandRunner: runner,
		Capabilities:  Capabilities{ExecuteCommands: true, ReadFS: true},
	})
	if err == nil {
		t.Fatal("expected go test failure to fail the harness")
	}
	if !strings.Contains(err.Error(), "build=0 vet=0 test=1") {
		t.Fatalf("expected failure summary to include test exit code, got %v", err)
	}
	if !strings.Contains(out.Content, "FAIL ./pkg") || !strings.Contains(out.Content, "## Test") {
		t.Fatalf("expected failed test output to be preserved, got:\n%s", out.Content)
	}
}

func TestTestHarnessFailsWhenCommandRunnerErrors(t *testing.T) {
	runner := &scriptedCommandRunner{
		errors: map[string]error{
			"go vet ./...": errors.New("sandbox command bridge failed"),
		},
	}
	h := NewTestHarness(nil)

	out, err := h.Run(context.Background(), Input{
		Task: types.Task{ID: "test-node"},
	}, Env{
		CommandRunner: runner,
		Capabilities:  Capabilities{ExecuteCommands: true, ReadFS: true},
	})
	if err == nil {
		t.Fatal("expected command runner error to fail the harness")
	}
	if !strings.Contains(err.Error(), "build=0 vet=-1 test=0") {
		t.Fatalf("expected runner error to become vet=-1 gate failure, got %v", err)
	}
	if !strings.Contains(out.Content, "sandbox command bridge failed") {
		t.Fatalf("expected command runner error in report, got:\n%s", out.Content)
	}
}
