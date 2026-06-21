package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Backend interface {
	Resolve(context.Context, Ref, string) (Secret, error)
	Revoke(context.Context, Ref, string) error
	Audit(context.Context, AuditEvent) error
}

type Secret struct {
	Ref   Ref    `json:"ref"`
	Value string `json:"value"`
}

type AuditEvent struct {
	Ref       Ref       `json:"ref"`
	Action    string    `json:"action"`
	Scope     string    `json:"scope"`
	Allowed   bool      `json:"allowed"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type HTTPBackend struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

func NewHTTPBackend(baseURL, token string) (*HTTPBackend, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("vault url is required")
	}
	return &HTTPBackend{BaseURL: baseURL, Token: strings.TrimSpace(token)}, nil
}

func (b *HTTPBackend) Resolve(ctx context.Context, ref Ref, scope string) (Secret, error) {
	if !ref.MatchesScope(scope) {
		err := fmt.Errorf("vault ref %s is not allowed for scope %q", ref.String(), scope)
		_ = b.Audit(ctx, AuditEvent{Ref: ref, Action: "resolve", Scope: scope, Allowed: false, Reason: err.Error(), CreatedAt: time.Now().UTC()})
		return Secret{}, err
	}
	var secret Secret
	if err := b.doJSON(ctx, http.MethodGet, "/v1/secrets/"+ref.Scope+"/"+ref.Name, nil, &secret); err != nil {
		_ = b.Audit(ctx, AuditEvent{Ref: ref, Action: "resolve", Scope: scope, Allowed: false, Reason: err.Error(), CreatedAt: time.Now().UTC()})
		return Secret{}, err
	}
	if secret.Ref.Scope == "" {
		secret.Ref = ref
	}
	_ = b.Audit(ctx, AuditEvent{Ref: ref, Action: "resolve", Scope: scope, Allowed: true, CreatedAt: time.Now().UTC()})
	return secret, nil
}

func (b *HTTPBackend) Revoke(ctx context.Context, ref Ref, scope string) error {
	if !ref.MatchesScope(scope) {
		err := fmt.Errorf("vault ref %s is not allowed for scope %q", ref.String(), scope)
		_ = b.Audit(ctx, AuditEvent{Ref: ref, Action: "revoke", Scope: scope, Allowed: false, Reason: err.Error(), CreatedAt: time.Now().UTC()})
		return err
	}
	err := b.doJSON(ctx, http.MethodDelete, "/v1/secrets/"+ref.Scope+"/"+ref.Name, nil, nil)
	_ = b.Audit(ctx, AuditEvent{Ref: ref, Action: "revoke", Scope: scope, Allowed: err == nil, Reason: errorString(err), CreatedAt: time.Now().UTC()})
	return err
}

func (b *HTTPBackend) Audit(ctx context.Context, event AuditEvent) error {
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}
	return b.doJSON(ctx, http.MethodPost, "/v1/audit", event, nil)
}

func (b *HTTPBackend) doJSON(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, b.BaseURL+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if b.Token != "" {
		req.Header.Set("Authorization", "Bearer "+b.Token)
	}
	resp, err := b.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("vault %s %s: status %d", method, path, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (b *HTTPBackend) client() *http.Client {
	if b.Client != nil {
		return b.Client
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
