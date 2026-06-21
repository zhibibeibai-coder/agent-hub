package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// Memory is a single knowledge record in a memory store.
type Memory struct {
	Path      string    `json:"path"`
	Content   string    `json:"content"`
	SHA256    string    `json:"sha256"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Tags      []string  `json:"tags,omitempty"`
	Version   int       `json:"version"`
}

// MemoryStore is a persistent knowledge base that survives session deletion.
// Sessions mount MemoryStores by ID to access accumulated knowledge.
type MemoryStore struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Memories    map[string]*Memory `json:"memories"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	mu          sync.RWMutex
	diskPath    string
}

// Upsert writes or updates a memory entry in the store.
// Automatically bumps version and recomputes SHA256.
func (ms *MemoryStore) Upsert(path, content string, tags ...string) (*Memory, error) {
	if len(content) > 100*1024 {
		return nil, fmt.Errorf("memory content exceeds 100KB limit")
	}

	ms.mu.Lock()
	defer ms.mu.Unlock()

	hash := sha256.Sum256([]byte(content))
	sha256Hex := hex.EncodeToString(hash[:])

	existing, ok := ms.Memories[path]
	if ok {
		existing.Content = content
		existing.SHA256 = sha256Hex
		existing.UpdatedAt = time.Now()
		existing.Version++
		if len(tags) > 0 {
			existing.Tags = tags
		}
		ms.UpdatedAt = time.Now()
		_ = ms.Save()
		return existing, nil
	}

	mem := &Memory{
		Path:      path,
		Content:   content,
		SHA256:    sha256Hex,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Tags:      tags,
		Version:   1,
	}
	ms.Memories[path] = mem
	ms.UpdatedAt = time.Now()
	_ = ms.Save()
	return mem, nil
}

// Get retrieves a memory by path.
func (ms *MemoryStore) Get(path string) (*Memory, bool) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	mem, ok := ms.Memories[path]
	return mem, ok
}

// Delete removes a memory by path.
func (ms *MemoryStore) Delete(path string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	if _, ok := ms.Memories[path]; !ok {
		return fmt.Errorf("memory %s not found", path)
	}
	delete(ms.Memories, path)
	ms.UpdatedAt = time.Now()
	_ = ms.Save()
	return nil
}

// ListByPrefix returns all memories under a path prefix.
func (ms *MemoryStore) ListByPrefix(prefix string) []*Memory {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var result []*Memory
	for path, mem := range ms.Memories {
		if len(path) >= len(prefix) && path[:len(prefix)] == prefix {
			result = append(result, mem)
		}
	}
	return result
}

// ListAll returns all memories in the store.
func (ms *MemoryStore) ListAll() []*Memory {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	result := make([]*Memory, 0, len(ms.Memories))
	for _, mem := range ms.Memories {
		result = append(result, mem)
	}
	return result
}

// Search finds memories whose content or path contains the query string.
func (ms *MemoryStore) Search(query string) []*Memory {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var result []*Memory
	for path, mem := range ms.Memories {
		if contains(path, query) || contains(mem.Content, query) {
			result = append(result, mem)
		}
	}
	return result
}

// Stats returns store statistics.
func (ms *MemoryStore) Stats() map[string]any {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	totalSize := 0
	for _, mem := range ms.Memories {
		totalSize += len(mem.Content)
	}
	return map[string]any{
		"id":            ms.ID,
		"name":          ms.Name,
		"memory_count":  len(ms.Memories),
		"total_size_kb": totalSize / 1024,
		"created_at":    ms.CreatedAt.Format(time.RFC3339),
		"updated_at":    ms.UpdatedAt.Format(time.RFC3339),
	}
}

// Save persists the store to disk.
func (ms *MemoryStore) Save() error {
	data, err := json.MarshalIndent(ms, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal memory store: %w", err)
	}
	if ms.diskPath == "" {
		return fmt.Errorf("memory store has no disk path")
	}
	if err := os.WriteFile(ms.diskPath, data, 0644); err != nil {
		return fmt.Errorf("write memory store: %w", err)
	}
	return nil
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
