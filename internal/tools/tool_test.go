package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 鈹€鈹€鈹€ ParseToolCalls 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func TestParseToolCalls_Valid(t *testing.T) {
	input := `<tool_call>
{"name":"read_file","arguments":{"path":"main.go"}}
</tool_call>`
	calls := ParseToolCalls(input)
	if len(calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(calls))
	}
	if calls[0].Name != "read_file" {
		t.Errorf("expected read_file, got %s", calls[0].Name)
	}
	if calls[0].Arguments["path"] != "main.go" {
		t.Errorf("expected path=main.go, got %v", calls[0].Arguments["path"])
	}
}

func TestParseToolCalls_Multiple(t *testing.T) {
	input := `<tool_call>
{"name":"read_file","arguments":{"path":"a.go"}}
</tool_call>
<tool_call>
{"name":"write_file","arguments":{"path":"out.go","content":"hello"}}
</tool_call>`
	calls := ParseToolCalls(input)
	if len(calls) != 2 {
		t.Fatalf("expected 2 calls, got %d", len(calls))
	}
}

func TestParseToolCalls_RejectsNonXML(t *testing.T) {
	calls := ParseToolCalls(`[{"name":"read_file","arguments":{"path":"x.go"}}]`)
	if len(calls) != 0 {
		t.Errorf("top-level JSON array should be rejected in v1, got %d calls", len(calls))
	}
}

func TestParseToolCalls_Empty(t *testing.T) {
	if len(ParseToolCalls("no tool calls here")) != 0 {
		t.Error("expected 0 calls")
	}
}

func TestParseToolCalls_PartialBlock(t *testing.T) {
	if len(ParseToolCalls(`<tool_call>{"name":"broken"`)) != 0 {
		t.Error("partial block should yield 0 calls")
	}
}

func TestParseToolCalls_MissingName(t *testing.T) {
	if len(ParseToolCalls(`<tool_call>\n{"arguments":{"path":"x.go"}}\n</tool_call>`)) != 0 {
		t.Error("tool call without name should be skipped")
	}
}

// 鈹€鈹€鈹€ Workspace Isolation 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func TestReadFile_WithinWorkspace(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.txt"), []byte("hello world"), 0644)

	tool := NewReadFileTool(dir)
	result, err := tool.Call(context.Background(), map[string]any{"path": "test.txt"})
	if err != nil {
		t.Fatalf("read_file failed: %v", err)
	}
	if !strings.Contains(result, "hello world") {
		t.Errorf("unexpected content: %q", result)
	}
}

func TestReadFile_EscapesWorkspace(t *testing.T) {
	dir := t.TempDir()
	tool := NewReadFileTool(dir)
	_, err := tool.Call(context.Background(), map[string]any{"path": "../../etc/passwd"})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Errorf("expected escape error, got: %v", err)
	}
}

func TestReadFile_RejectsSiblingPrefixEscape(t *testing.T) {
	parent := t.TempDir()
	workspace := filepath.Join(parent, "ws")
	sibling := filepath.Join(parent, "ws2")
	if err := os.MkdirAll(workspace, 0755); err != nil {
		t.Fatalf("mkdir workspace: %v", err)
	}
	if err := os.MkdirAll(sibling, 0755); err != nil {
		t.Fatalf("mkdir sibling: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sibling, "secret.txt"), []byte("secret"), 0644); err != nil {
		t.Fatalf("write sibling file: %v", err)
	}

	tool := NewReadFileTool(workspace)
	_, err := tool.Call(context.Background(), map[string]any{"path": "../ws2/secret.txt"})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("expected sibling prefix escape to be rejected, got: %v", err)
	}
}

func TestWriteFile_WithinWorkspace(t *testing.T) {
	dir := t.TempDir()
	tool := NewWriteFileTool(dir)
	result, err := tool.Call(context.Background(), map[string]any{
		"path": "sub/dir/output.go", "content": "package main",
	})
	if err != nil {
		t.Fatalf("write_file failed: %v", err)
	}
	if !strings.Contains(result, "ok: wrote") {
		t.Errorf("unexpected result: %q", result)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "sub/dir/output.go"))
	if string(data) != "package main" {
		t.Errorf("file content mismatch")
	}
}

func TestWriteFile_EscapesWorkspace(t *testing.T) {
	dir := t.TempDir()
	tool := NewWriteFileTool(dir)
	_, err := tool.Call(context.Background(), map[string]any{
		"path": "../outside.txt", "content": "nope",
	})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Errorf("expected escape error, got: %v", err)
	}
}

func TestWriteFile_RejectsAbsoluteEscape(t *testing.T) {
	parent := t.TempDir()
	workspace := filepath.Join(parent, "ws")
	outside := filepath.Join(parent, "outside.txt")
	if err := os.MkdirAll(workspace, 0755); err != nil {
		t.Fatalf("mkdir workspace: %v", err)
	}

	tool := NewWriteFileTool(workspace)
	_, err := tool.Call(context.Background(), map[string]any{
		"path": outside, "content": "nope",
	})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("expected absolute escape to be rejected, got: %v", err)
	}
}

// 鈹€鈹€鈹€ GitDiff 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func TestGitDiff_ReadOnly(t *testing.T) {
	dir := t.TempDir()
	runCmd(t, dir, "git", "init")
	runCmd(t, dir, "git", "config", "user.email", "test@test")
	runCmd(t, dir, "git", "config", "user.name", "test")
	os.WriteFile(filepath.Join(dir, "readme.md"), []byte("hello"), 0644)
	runCmd(t, dir, "git", "add", ".")
	runCmd(t, dir, "git", "commit", "-m", "init")
	os.WriteFile(filepath.Join(dir, "readme.md"), []byte("hello world"), 0644)

	result, err := NewGitDiffTool(dir).Call(context.Background(), nil)
	if err != nil {
		t.Fatalf("git_diff failed: %v", err)
	}
	if !strings.Contains(result, "hello world") {
		t.Errorf("diff should show the change: %q", result)
	}
}

// 鈹€鈹€鈹€ Registry 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func TestRegistry_SkipsUnknown(t *testing.T) {
	reg := NewRegistry()
	reg.Register(NewReadFileTool("/tmp"))
	resolved := reg.Resolve([]string{"read_file", "nonexistent"})
	if len(resolved) != 1 || resolved[0].Name() != "read_file" {
		t.Errorf("expected only read_file resolved, got %v", resolved)
	}
}

func TestRegistry_DeterministicOrder(t *testing.T) {
	reg := NewRegistry()
	reg.Register(NewWriteFileTool("/tmp"))
	reg.Register(NewReadFileTool("/tmp"))
	reg.Register(NewGitDiffTool("/tmp"))

	a := reg.Resolve([]string{"write_file", "read_file", "git_diff"})
	b := reg.Resolve([]string{"git_diff", "read_file", "write_file"})
	for i := range a {
		if a[i].Name() != b[i].Name() {
			t.Fatal("registry order must be deterministic (sorted by name)")
		}
	}
}

func runCmd(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	c := exec.Command(name, args...)
	c.Dir = dir
	_ = c.Run()
}
