package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// MemoryManager manages all memory stores.
// Loads from disk on startup, persists on every mutation.
type MemoryManager struct {
	stores map[string]*MemoryStore
	dir    string
	mu     sync.RWMutex
}

// NewMemoryManager creates a memory manager backed by disk.
func NewMemoryManager(diskDir string) (*MemoryManager, error) {
	if err := os.MkdirAll(diskDir, 0755); err != nil {
		return nil, fmt.Errorf("create memory dir: %w", err)
	}

	mm := &MemoryManager{
		stores: make(map[string]*MemoryStore),
		dir:    diskDir,
	}

	entries, _ := os.ReadDir(diskDir)
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(diskDir, e.Name()))
		if err != nil {
			continue
		}
		var ms MemoryStore
		if err := json.Unmarshal(data, &ms); err != nil {
			continue
		}
		ms.diskPath = filepath.Join(diskDir, e.Name())
		mm.stores[ms.ID] = &ms
	}

	return mm, nil
}

// CreateStore creates a new memory store.
func (mm *MemoryManager) CreateStore(name, description string) (*MemoryStore, error) {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	id := mm.uniqueMemoryStoreIDLocked(time.Now().UnixNano())
	ms := &MemoryStore{
		ID:          id,
		Name:        name,
		Description: description,
		Memories:    make(map[string]*Memory),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		diskPath:    filepath.Join(mm.dir, id+".json"),
	}
	mm.stores[id] = ms
	return ms, ms.Save()
}

func (mm *MemoryManager) uniqueMemoryStoreIDLocked(nano int64) string {
	base := fmt.Sprintf("mem-%d", nano)
	if _, exists := mm.stores[base]; !exists {
		return base
	}
	for suffix := 1; ; suffix++ {
		id := fmt.Sprintf("%s-%d", base, suffix)
		if _, exists := mm.stores[id]; !exists {
			return id
		}
	}
}

// GetOrCreateStore returns an existing store by name or creates it.
func (mm *MemoryManager) GetOrCreateStore(name, description string) (*MemoryStore, error) {
	mm.mu.RLock()
	for _, ms := range mm.stores {
		if ms.Name == name {
			mm.mu.RUnlock()
			return ms, nil
		}
	}
	mm.mu.RUnlock()
	return mm.CreateStore(name, description)
}

// GetStore returns a memory store by ID.
func (mm *MemoryManager) GetStore(id string) *MemoryStore {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	return mm.stores[id]
}

// ListStores returns all memory stores.
func (mm *MemoryManager) ListStores() []*MemoryStore {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	result := make([]*MemoryStore, 0, len(mm.stores))
	for _, ms := range mm.stores {
		result = append(result, ms)
	}
	return result
}

// DeleteStore removes a memory store and its disk file.
func (mm *MemoryManager) DeleteStore(id string) error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	ms, ok := mm.stores[id]
	if !ok {
		return fmt.Errorf("memory store %s not found", id)
	}
	delete(mm.stores, id)
	os.Remove(ms.diskPath)
	return nil
}
