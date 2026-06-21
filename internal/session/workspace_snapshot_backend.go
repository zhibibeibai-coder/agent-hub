package session

import (
	"fmt"
	"path/filepath"
	"strings"
)

// WorkspaceSnapshotBackend is the adapter seam for workspace snapshot bytes.
//
// The local file adapter is the phase-local implementation. A cloud artifact
// adapter can later implement this interface while the session tree keeps only
// checkpoint metadata and snapshot refs.
type WorkspaceSnapshotBackend interface {
	Capture(store *Store, sourceDir string, opts WorkspaceSnapshotOptions) (string, error)
	Restore(store *Store, snapshotRef, targetDir string) error
	Description() string
}

type WorkspaceSnapshotOptions struct {
	Name    string
	RootDir string
}

type FileWorkspaceSnapshotBackend struct {
	RootDir string
}

func NewFileWorkspaceSnapshotBackend(rootDir string) *FileWorkspaceSnapshotBackend {
	return &FileWorkspaceSnapshotBackend{RootDir: strings.TrimSpace(rootDir)}
}

func (b *FileWorkspaceSnapshotBackend) Capture(store *Store, sourceDir string, opts WorkspaceSnapshotOptions) (string, error) {
	if store == nil {
		return "", fmt.Errorf("session store is required")
	}
	sourceDir = strings.TrimSpace(sourceDir)
	if sourceDir == "" {
		return "", fmt.Errorf("workspace source directory is required")
	}
	rootDir := strings.TrimSpace(opts.RootDir)
	if rootDir == "" {
		rootDir = b.RootDir
	}
	if rootDir == "" {
		rootDir = filepath.Join(filepath.Dir(sourceDir), "_snapshots")
	}
	name := sanitizeWorkspaceSnapshotName(opts.Name)
	if name == "" {
		name = "workspace"
	}
	snapshotPath := filepath.Join(rootDir, name)
	if err := CopyWorkspace(sourceDir, snapshotPath); err != nil {
		return "", err
	}
	return store.SetWorkspaceSnapshot(&WorkspaceSnapshot{
		SourcePath: sourceDir,
		StoredPath: snapshotPath,
		Backend:    "file",
	}), nil
}

func (b *FileWorkspaceSnapshotBackend) Restore(store *Store, snapshotRef, targetDir string) error {
	if store == nil {
		return fmt.Errorf("session store is required")
	}
	ws := store.GetWorkspaceSnapshot(snapshotRef)
	if ws == nil {
		return fmt.Errorf("workspace snapshot %s not found", snapshotRef)
	}
	if ws.Backend != "" && ws.Backend != "file" {
		return fmt.Errorf("workspace snapshot %s uses backend %q, not file", snapshotRef, ws.Backend)
	}
	return CopyWorkspace(ws.StoredPath, targetDir)
}

func (b *FileWorkspaceSnapshotBackend) Description() string {
	if b.RootDir == "" {
		return "file:auto"
	}
	return "file:" + b.RootDir
}

func sanitizeWorkspaceSnapshotName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_' || r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-_.")
}
