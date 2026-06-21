package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveReadableWithinWorkspace(workspace, userPath string) (string, error) {
	workspaceAbs, workspaceReal, targetAbs, err := resolveLexicalWithinWorkspace(workspace, userPath)
	if err != nil {
		return "", err
	}
	if err := ensureExistingPathSegmentsWithinWorkspace(workspaceAbs, workspaceReal, targetAbs); err != nil {
		return "", err
	}
	targetReal, err := realPathForExisting(targetAbs)
	if err != nil {
		return "", err
	}
	if !isWithin(workspaceReal, targetReal) {
		return "", fmt.Errorf("path escapes workspace through symlink")
	}
	return targetReal, nil
}

func resolveWritableWithinWorkspace(workspace, userPath string) (string, error) {
	workspaceAbs, workspaceReal, targetAbs, err := resolveLexicalWithinWorkspace(workspace, userPath)
	if err != nil {
		return "", err
	}
	if err := ensureExistingPathSegmentsWithinWorkspace(workspaceAbs, workspaceReal, targetAbs); err != nil {
		return "", err
	}
	if targetReal, err := realPathForExisting(targetAbs); err == nil {
		if !isWithin(workspaceReal, targetReal) {
			return "", fmt.Errorf("path escapes workspace through symlink")
		}
		return targetAbs, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}

	parentReal, err := existingParentRealPath(targetAbs)
	if err != nil {
		return "", err
	}
	if !isWithin(workspaceReal, parentReal) {
		return "", fmt.Errorf("path escapes workspace through symlink")
	}
	return targetAbs, nil
}

func resolveLexicalWithinWorkspace(workspace, userPath string) (string, string, string, error) {
	workspaceAbs, err := filepath.Abs(workspace)
	if err != nil {
		return "", "", "", err
	}
	workspaceReal, err := realPathForExisting(workspaceAbs)
	if err != nil {
		return "", "", "", err
	}
	targetPath := userPath
	if !filepath.IsAbs(targetPath) {
		targetPath = filepath.Join(workspaceAbs, userPath)
	}
	targetAbs, err := filepath.Abs(targetPath)
	if err != nil {
		return "", "", "", err
	}
	if !isWithin(workspaceAbs, targetAbs) {
		return "", "", "", fmt.Errorf("path escapes workspace")
	}
	return workspaceAbs, workspaceReal, targetAbs, nil
}

func existingParentRealPath(path string) (string, error) {
	dir := filepath.Dir(path)
	for {
		if _, err := os.Lstat(dir); err == nil {
			return realPathForExisting(dir)
		} else if !os.IsNotExist(err) {
			return "", err
		}
		next := filepath.Dir(dir)
		if next == dir {
			return "", fmt.Errorf("no existing parent for %s", path)
		}
		dir = next
	}
}

func ensureExistingPathSegmentsWithinWorkspace(workspaceAbs, workspaceReal, targetAbs string) error {
	current := targetAbs
	var existing []string
	for {
		if _, err := os.Lstat(current); err == nil {
			existing = append(existing, current)
		} else if !os.IsNotExist(err) {
			return err
		}
		if samePath(current, workspaceAbs) {
			break
		}
		next := filepath.Dir(current)
		if next == current {
			break
		}
		current = next
	}
	for _, path := range existing {
		real, err := realPathForExisting(path)
		if err != nil {
			return err
		}
		if !isWithin(workspaceReal, real) {
			return fmt.Errorf("path escapes workspace through symlink")
		}
	}
	return nil
}

func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func isWithin(root, target string) bool {
	root = normalizePathForCompare(root)
	target = normalizePathForCompare(target)
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func normalizePathForCompare(path string) string {
	path = filepath.Clean(path)
	if strings.HasPrefix(path, `\\?\`) {
		path = path[4:]
	}
	return strings.ToLower(path)
}

func realPathForExisting(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return "", err
	}
	real, evalErr := filepath.EvalSymlinks(abs)
	if evalErr == nil {
		return real, nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", evalErr
	}
	return abs, nil
}
