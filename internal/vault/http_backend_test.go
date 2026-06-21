package vault

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseRefRequiresScopedVaultRef(t *testing.T) {
	ref, err := ParseRef("vault://task-1/github-token")
	if err != nil {
		t.Fatal(err)
	}
	if ref.String() != "vault://task-1/github-token" || !ref.MatchesScope("task-1") {
		t.Fatalf("unexpected ref: %#v", ref)
	}
	for _, value := range []string{"", "env://TOKEN", "vault://missing", "vault:////"} {
		if _, err := ParseRef(value); err == nil {
			t.Fatalf("expected %q to be rejected", value)
		}
	}
}

func TestHTTPBackendResolveAndRevokeAreScopedAndAudited(t *testing.T) {
	server := newVaultTestServer(t)
	defer server.Close()
	backend, err := NewHTTPBackend(server.URL, "vault-token")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := ParseRef("vault://task-1/github-token")
	if err != nil {
		t.Fatal(err)
	}
	secret, err := backend.Resolve(t.Context(), ref, "task-1")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if secret.Value != "secret-value" || server.auth != "Bearer vault-token" {
		t.Fatalf("unexpected secret/auth: %#v auth=%q", secret, server.auth)
	}
	if err := backend.Revoke(t.Context(), ref, "task-1"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := backend.Resolve(t.Context(), ref, "task-1"); err == nil {
		t.Fatal("expected revoked secret to be unavailable")
	}
	if got := server.auditSummary(); !strings.Contains(got, "resolve:true:task-1") ||
		!strings.Contains(got, "revoke:true:task-1") ||
		!strings.Contains(got, "resolve:false:task-1") {
		t.Fatalf("missing audit evidence: %s", got)
	}
}

func TestHTTPBackendRejectsCrossScopeBeforeRemoteResolve(t *testing.T) {
	server := newVaultTestServer(t)
	defer server.Close()
	backend, err := NewHTTPBackend(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := ParseRef("vault://task-1/github-token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := backend.Resolve(t.Context(), ref, "task-2"); err == nil {
		t.Fatal("expected cross-scope resolve to fail closed")
	}
	if server.resolveCalls != 0 {
		t.Fatalf("cross-scope resolve should not call secret endpoint, got %d", server.resolveCalls)
	}
	if got := server.auditSummary(); !strings.Contains(got, "resolve:false:task-2") {
		t.Fatalf("cross-scope denial should be audited: %s", got)
	}
}

type vaultTestServer struct {
	*httptest.Server
	auth         string
	secret       string
	resolveCalls int
	audits       []AuditEvent
}

func newVaultTestServer(t *testing.T) *vaultTestServer {
	t.Helper()
	s := &vaultTestServer{secret: "secret-value"}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/secrets/task-1/github-token", func(w http.ResponseWriter, r *http.Request) {
		s.auth = r.Header.Get("Authorization")
		switch r.Method {
		case http.MethodGet:
			s.resolveCalls++
			if s.secret == "" {
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(Secret{Ref: Ref{Scope: "task-1", Name: "github-token"}, Value: s.secret})
		case http.MethodDelete:
			s.secret = ""
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/v1/audit", func(w http.ResponseWriter, r *http.Request) {
		var event AuditEvent
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		s.audits = append(s.audits, event)
		w.WriteHeader(http.StatusNoContent)
	})
	s.Server = httptest.NewServer(mux)
	return s
}

func (s *vaultTestServer) auditSummary() string {
	var parts []string
	for _, event := range s.audits {
		parts = append(parts, event.Action+":"+boolString(event.Allowed)+":"+event.Scope)
	}
	return strings.Join(parts, ",")
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
