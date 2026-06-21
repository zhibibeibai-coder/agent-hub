package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// SessionStoreBackend is the persistence adapter seam for session state.
//
// FileSessionStoreBackend is the phase-local implementation. A cloud backend
// can later implement this same interface without moving state back into
// workers, the coordinator, or DAG execution.
type SessionStoreBackend interface {
	Load() (*PersistedState, error)
	Save(PersistedState) error
	Description() string
}

type FileSessionStoreBackend struct {
	Path string
}

func NewFileSessionStoreBackend(path string) (*FileSessionStoreBackend, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("session persistence path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("create session store directory: %w", err)
	}
	return &FileSessionStoreBackend{Path: path}, nil
}

func (b *FileSessionStoreBackend) Load() (*PersistedState, error) {
	data, err := os.ReadFile(b.Path)
	if err != nil {
		return nil, fmt.Errorf("read session store: %w", err)
	}
	var sp PersistedState
	if err := json.Unmarshal(data, &sp); err != nil {
		return nil, fmt.Errorf("unmarshal session store: %w", err)
	}
	return &sp, nil
}

func (b *FileSessionStoreBackend) Save(sp PersistedState) error {
	data, err := json.MarshalIndent(sp, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal session store: %w", err)
	}
	if err := os.WriteFile(b.Path, data, 0644); err != nil {
		return fmt.Errorf("write session store: %w", err)
	}
	return nil
}

func (b *FileSessionStoreBackend) Description() string {
	return "file:" + b.Path
}

// NewDurableStore creates a Store backed by a local JSON SessionStore file.
//
// This is the local adapter for the target SessionStore seam: callers keep using
// Store, while every mutation is flushed to durable storage when persistence is
// enabled. A future cloud adapter can replace this file-backed path without
// changing worker/coordinator code.
func NewDurableStore(path string) (*Store, error) {
	store := NewStore()
	if err := store.EnablePersistence(path); err != nil {
		return nil, err
	}
	return store, nil
}

// EnablePersistence turns on mutation-time autosave for this store.
func (s *Store) EnablePersistence(path string) error {
	backend, err := NewFileSessionStoreBackend(path)
	if err != nil {
		return err
	}
	return s.EnablePersistenceBackend(backend)
}

func (s *Store) EnablePersistenceBackend(backend SessionStoreBackend) error {
	if backend == nil {
		return fmt.Errorf("session persistence backend is required")
	}
	if sp, err := backend.Load(); err == nil {
		s.applyPersistedState(*sp)
	} else if !isNotExistErr(err) {
		return err
	}

	s.mu.Lock()
	s.persistBackend = backend
	s.persistErr = nil
	s.mu.Unlock()
	return s.autosave()
}

// LastPersistenceError returns the latest autosave failure, if any.
func (s *Store) LastPersistenceError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.persistErr
}

func (s *Store) autosave() error {
	s.mu.RLock()
	backend := s.persistBackend
	s.mu.RUnlock()
	if backend == nil {
		return nil
	}

	err := s.saveToBackend(backend)
	s.mu.Lock()
	s.persistErr = err
	s.mu.Unlock()
	return err
}

func isNotExistErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, os.ErrNotExist) {
		return true
	}
	return errors.Is(errors.Unwrap(err), os.ErrNotExist) || strings.Contains(err.Error(), os.ErrNotExist.Error())
}

func copyPersistedState(sp PersistedState) (PersistedState, error) {
	var buf strings.Builder
	if err := json.NewEncoder(&buf).Encode(sp); err != nil {
		return PersistedState{}, err
	}
	var out PersistedState
	if err := json.NewDecoder(strings.NewReader(buf.String())).Decode(&out); err != nil && !errors.Is(err, io.EOF) {
		return PersistedState{}, err
	}
	return out, nil
}
