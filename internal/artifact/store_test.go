package artifact

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalStoreBackendDiscoversStructuredArtifactRefs(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "nested", "result.txt")
	content := []byte("artifact-data")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	refs, err := NewLocalStoreBackend().Discover(root, "node-a")
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	ref := refs["nested/result.txt"]
	if ref.Name != "nested/result.txt" || ref.Namespace != "node-a" || ref.RelativePath != "nested/result.txt" {
		t.Fatalf("unexpected ref identity: %#v", ref)
	}
	if ref.Backend != "file" || ref.Ref != "file:"+filepath.Clean(path) || ref.LocalPath != filepath.Clean(path) {
		t.Fatalf("unexpected local backend ref: %#v", ref)
	}
	if ref.SizeBytes != int64(len(content)) {
		t.Fatalf("unexpected size: %#v", ref)
	}
	expectedSHA := fmt.Sprintf("%x", sha256.Sum256(content))
	if ref.SHA256 != expectedSHA {
		t.Fatalf("expected sha %s, got %s", expectedSHA, ref.SHA256)
	}

	legacy := LegacyPaths(refs)
	if legacy["nested/result.txt"] != filepath.Clean(path) {
		t.Fatalf("legacy path compatibility missing: %#v", legacy)
	}
}

func TestNormalizeLegacyAndRefsBackfillsStructuredRefs(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "report.md")
	if err := os.WriteFile(path, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	paths, refs := NormalizeLegacyAndRefs(map[string]string{"report": path}, nil, "write")
	if paths["report"] != filepath.Clean(path) {
		t.Fatalf("expected normalized legacy path, got %#v", paths)
	}
	ref := refs["report"]
	if ref.Name != "report" || ref.Namespace != "write" || ref.Backend != "file" || ref.LocalPath != filepath.Clean(path) || ref.SHA256 == "" {
		t.Fatalf("expected structured ref backfill, got %#v", ref)
	}
}
