package session

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestHTTPSessionStoreBackendSavesAndReloadsRemoteState(t *testing.T) {
	server := newRemoteSessionStoreTestServer(t)
	defer server.Close()
	backend, err := NewHTTPSessionStoreBackend(server.URL, "token-1")
	if err != nil {
		t.Fatal(err)
	}
	store := NewStore()
	if err := store.EnablePersistenceBackend(backend); err != nil {
		t.Fatalf("enable remote backend: %v", err)
	}
	sessionID := store.NewSession("coder", "remote session store")
	if err := store.Record(sessionID, []types.Message{{Role: "assistant", Content: "done"}}, nil, SessionMetrics{
		Tokens:  77,
		Model:   "remote-model",
		Success: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.LastPersistenceError(); err != nil {
		t.Fatalf("autosave remote backend: %v", err)
	}
	if server.auth != "Bearer token-1" {
		t.Fatalf("expected bearer auth, got %q", server.auth)
	}

	reloaded := NewStore()
	reloadBackend, err := NewHTTPSessionStoreBackend(server.URL, "token-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := reloaded.EnablePersistenceBackend(reloadBackend); err != nil {
		t.Fatalf("reload remote backend: %v", err)
	}
	if got := reloaded.Current("coder"); got != sessionID {
		t.Fatalf("expected reloaded head %q, got %q", sessionID, got)
	}
	node := reloaded.GetNode(sessionID)
	if node == nil || node.State == nil || node.State.ModelUsed != "remote-model" {
		t.Fatalf("expected reloaded state, got %#v", node)
	}
}

func TestHTTPSessionStoreBackendDetectsETagConflict(t *testing.T) {
	server := newRemoteSessionStoreTestServer(t)
	defer server.Close()
	first, err := NewHTTPSessionStoreBackend(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewHTTPSessionStoreBackend(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Load(); !os.IsNotExist(err) {
		t.Fatalf("expected missing initial state, got %v", err)
	}
	if _, err := second.Load(); !os.IsNotExist(err) {
		t.Fatalf("expected missing initial state, got %v", err)
	}
	if err := first.Save(PersistedState{Heads: map[string]string{"coder": "session-1"}}); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := second.Save(PersistedState{Heads: map[string]string{"coder": "session-2"}}); err == nil {
		t.Fatal("expected etag conflict from stale remote session backend")
	}
}

type remoteSessionStoreTestServer struct {
	*httptest.Server
	state []byte
	etag  string
	auth  string
}

func newRemoteSessionStoreTestServer(t *testing.T) *remoteSessionStoreTestServer {
	t.Helper()
	s := &remoteSessionStoreTestServer{etag: "missing"}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.auth = r.Header.Get("Authorization")
		switch r.Method {
		case http.MethodGet:
			if len(s.state) == 0 {
				w.Header().Set("ETag", s.etag)
				http.NotFound(w, r)
				return
			}
			w.Header().Set("ETag", s.etag)
			_, _ = w.Write(s.state)
		case http.MethodPut:
			if match := r.Header.Get("If-Match"); match != "" && match != s.etag {
				http.Error(w, "etag conflict", http.StatusPreconditionFailed)
				return
			}
			var sp PersistedState
			if err := json.NewDecoder(r.Body).Decode(&sp); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			data, err := json.Marshal(sp)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			s.state = data
			s.etag = s.etag + "-next"
			w.Header().Set("ETag", s.etag)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	return s
}
