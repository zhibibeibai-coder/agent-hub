package worker

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewSandboxFactory_DefaultWarmPoolDisabled(t *testing.T) {
	f := NewSandboxFactory(SandboxFactoryConfig{})
	if f.warmSize != 0 {
		t.Fatalf("expected default warm pool size 0, got %d", f.warmSize)
	}
}

func TestIsSandboxResourceExhausted(t *testing.T) {
	if !isSandboxResourceExhausted(errors.New(`POST /sandboxes HTTP 500: {"code":500,"message":"CubeMaster returned error code 130597: no more resource"}`)) {
		t.Fatalf("expected resource exhaustion error to be detected")
	}
	if isSandboxResourceExhausted(errors.New("other failure")) {
		t.Fatalf("did not expect unrelated error to be treated as resource exhaustion")
	}
}

func TestSandboxFactoryReleaseDestroysUsedSandboxAndRefillsWithFreshHandle(t *testing.T) {
	var deletes atomic.Int64
	var creates atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodDelete && r.URL.Path == "/sandboxes/sb-used":
			deletes.Add(1)
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/sandboxes":
			creates.Add(1)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"sandboxID": "sb-fresh"})
		case r.Method == http.MethodGet && r.URL.Path == "/sandboxes/sb-fresh":
			w.WriteHeader(http.StatusOK)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	f := &SandboxFactory{
		apiURL:     server.URL,
		apiKey:     "api-key",
		httpClient: server.Client(),
		warmPool:   make(chan *SandboxHandle, 1),
		warmSize:   1,
	}
	f.activeCount.Store(1)
	used := &SandboxHandle{ID: "sb-used", factory: f, createdAt: time.Now()}

	f.Release(used)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if deletes.Load() == 1 && len(f.warmPool) == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if deletes.Load() != 1 {
		t.Fatalf("expected used sandbox to be destroyed once, got %d deletes", deletes.Load())
	}
	if len(f.warmPool) != 1 {
		t.Fatalf("expected warm pool to be refilled with a fresh sandbox, got len=%d", len(f.warmPool))
	}

	acquired, err := f.Acquire(context.Background())
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	if acquired.ID == used.ID {
		t.Fatalf("expected release to avoid reusing used sandbox %q", used.ID)
	}
	if creates.Load() != 1 {
		t.Fatalf("expected exactly one fresh warm-pool create, got %d", creates.Load())
	}
}
