package artifact

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// StoreBackend is the adapter seam for artifact references.
//
// The local adapter preserves Phase 2 filesystem behavior while checkpoints
// and work orders start carrying backend-neutral refs.
type StoreBackend interface {
	Discover(rootDir, namespace string) (map[string]types.ArtifactRef, error)
	Description() string
}

type LocalStoreBackend struct{}

func NewLocalStoreBackend() *LocalStoreBackend {
	return &LocalStoreBackend{}
}

func (b *LocalStoreBackend) Discover(rootDir, namespace string) (map[string]types.ArtifactRef, error) {
	rootDir = strings.TrimSpace(rootDir)
	if rootDir == "" {
		return nil, nil
	}
	info, err := os.Stat(rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("artifact root is not a directory: %s", rootDir)
	}

	refs := make(map[string]types.ArtifactRef)
	err = filepath.WalkDir(rootDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		ref, err := localArtifactRef(path, rel, namespace)
		if err != nil {
			return err
		}
		refs[rel] = ref
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, nil
	}
	return refs, nil
}

func (b *LocalStoreBackend) Description() string {
	return "file"
}

func LegacyPaths(refs map[string]types.ArtifactRef) map[string]string {
	if len(refs) == 0 {
		return nil
	}
	out := make(map[string]string, len(refs))
	for key, ref := range refs {
		path := strings.TrimSpace(ref.LocalPath)
		if path == "" && ref.Backend == "file" {
			path = strings.TrimPrefix(ref.Ref, "file:")
		}
		if path != "" {
			out[key] = filepath.Clean(path)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func NormalizeLegacyAndRefs(paths map[string]string, refs map[string]types.ArtifactRef, namespace string) (map[string]string, map[string]types.ArtifactRef) {
	normalizedRefs := CloneRefs(refs)
	if len(paths) > 0 {
		if normalizedRefs == nil {
			normalizedRefs = make(map[string]types.ArtifactRef, len(paths))
		}
		for name, path := range paths {
			if _, exists := normalizedRefs[name]; exists {
				continue
			}
			converted := FromLegacyPaths(map[string]string{name: path}, namespace)
			if ref, ok := converted[name]; ok {
				normalizedRefs[name] = ref
			}
		}
	}

	normalizedPaths := LegacyPaths(normalizedRefs)
	if len(paths) > 0 {
		if normalizedPaths == nil {
			normalizedPaths = make(map[string]string, len(paths))
		}
		for name, path := range paths {
			if strings.TrimSpace(path) == "" {
				continue
			}
			if _, exists := normalizedPaths[name]; !exists {
				normalizedPaths[name] = filepath.Clean(path)
			}
		}
	}
	return normalizedPaths, normalizedRefs
}

func CloneRefs(src map[string]types.ArtifactRef) map[string]types.ArtifactRef {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]types.ArtifactRef, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func CloneNestedRefs(src map[string]map[string]types.ArtifactRef) map[string]map[string]types.ArtifactRef {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]map[string]types.ArtifactRef, len(src))
	for key, value := range src {
		dst[key] = CloneRefs(value)
	}
	return dst
}

func FromLegacyPaths(paths map[string]string, namespace string) map[string]types.ArtifactRef {
	if len(paths) == 0 {
		return nil
	}
	refs := make(map[string]types.ArtifactRef, len(paths))
	for name, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		ref, err := localArtifactRef(path, name, namespace)
		if err != nil {
			clean := filepath.Clean(path)
			ref = types.ArtifactRef{
				Name:         name,
				Namespace:    strings.TrimSpace(namespace),
				RelativePath: name,
				Backend:      "file",
				Ref:          "file:" + clean,
				LocalPath:    clean,
			}
		}
		refs[name] = ref
	}
	if len(refs) == 0 {
		return nil
	}
	return refs
}

func NamespaceRefs(prefix string, refs map[string]types.ArtifactRef) map[string]types.ArtifactRef {
	if len(refs) == 0 {
		return nil
	}
	out := make(map[string]types.ArtifactRef, len(refs))
	for key, ref := range refs {
		mergedKey := namespacedKey(prefix, key)
		ref.Name = mergedKey
		ref.Namespace = namespacedKey(prefix, ref.Namespace)
		out[mergedKey] = ref
	}
	return out
}

func localArtifactRef(path, rel, namespace string) (types.ArtifactRef, error) {
	info, err := os.Stat(path)
	if err != nil {
		return types.ArtifactRef{}, err
	}
	sum, err := fileSHA256(path)
	if err != nil {
		return types.ArtifactRef{}, err
	}
	clean := filepath.Clean(path)
	return types.ArtifactRef{
		Name:         rel,
		Namespace:    strings.TrimSpace(namespace),
		RelativePath: rel,
		Backend:      "file",
		Ref:          "file:" + clean,
		LocalPath:    clean,
		SizeBytes:    info.Size(),
		SHA256:       sum,
		CreatedAt:    info.ModTime(),
	}, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func namespacedKey(prefix, key string) string {
	prefix = strings.Trim(prefix, "/")
	key = strings.Trim(key, "/")
	if prefix == "" {
		return key
	}
	if key == "" {
		return prefix
	}
	return prefix + "/" + key
}
