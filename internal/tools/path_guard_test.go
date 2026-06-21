package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReadFileRejectsSymlinkEscape(t *testing.T) {
	workspace, outside := pathGuardFixture(t)
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	mustLink(t, filepath.Join(workspace, "secret-link.txt"), filepath.Join(outside, "secret.txt"))

	_, err := NewReadFileTool(workspace).Call(context.Background(), map[string]any{"path": "secret-link.txt"})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("expected symlink read escape rejection, got %v", err)
	}
}

func TestReadFileRejectsSymlinkDirectoryEscape(t *testing.T) {
	workspace, outside := pathGuardFixture(t)
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	mustLink(t, filepath.Join(workspace, "linkdir"), outside)

	_, err := NewReadFileTool(workspace).Call(context.Background(), map[string]any{"path": "linkdir/secret.txt"})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("expected symlink directory read escape rejection, got %v", err)
	}
}

func TestWriteFileRejectsSymlinkDirectoryEscape(t *testing.T) {
	workspace, outside := pathGuardFixture(t)
	mustLink(t, filepath.Join(workspace, "linkdir"), outside)

	_, err := NewWriteFileTool(workspace).Call(context.Background(), map[string]any{
		"path": "linkdir/out.txt", "content": "nope",
	})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("expected symlink write escape rejection, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(outside, "out.txt")); !os.IsNotExist(statErr) {
		t.Fatalf("outside target should not be written, stat err=%v", statErr)
	}
}

func TestPathGuardAllowsNormalWorkspaceReadWrite(t *testing.T) {
	workspace, _ := pathGuardFixture(t)
	tool := NewWriteFileTool(workspace)
	if _, err := tool.Call(context.Background(), map[string]any{"path": "safe/out.txt", "content": "ok"}); err != nil {
		t.Fatalf("normal write failed: %v", err)
	}
	content, err := NewReadFileTool(workspace).Call(context.Background(), map[string]any{"path": "safe/out.txt"})
	if err != nil || strings.TrimSpace(content) != "ok" {
		t.Fatalf("normal read failed, content=%q err=%v", content, err)
	}
}

func pathGuardFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	outside := filepath.Join(root, "outside")
	if err := os.MkdirAll(workspace, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatal(err)
	}
	return workspace, outside
}

func mustLink(t *testing.T, linkPath, target string) {
	t.Helper()
	linkErr := os.Symlink(target, linkPath)
	if linkErr == nil {
		return
	}
	if runtime.GOOS != "windows" {
		t.Skipf("symlink unavailable: %v", linkErr)
	}
	if stat, statErr := os.Stat(target); statErr == nil && stat.IsDir() {
		cmd := exec.Command("cmd", "/c", "mklink", "/J", linkPath, target)
		if out, cmdErr := cmd.CombinedOutput(); cmdErr == nil {
			_ = out
			return
		}
	}
	t.Skip("symlink/junction unavailable in this environment")
}
