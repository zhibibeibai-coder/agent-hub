package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type HTTPSessionStoreBackend struct {
	URL    string
	Token  string
	Client *http.Client
	etag   string
}

func NewHTTPSessionStoreBackend(url, token string) (*HTTPSessionStoreBackend, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, fmt.Errorf("remote session store url is required")
	}
	return &HTTPSessionStoreBackend{URL: url, Token: strings.TrimSpace(token)}, nil
}

func NewHTTPSessionStoreBackendFromEnv() (*HTTPSessionStoreBackend, error) {
	return NewHTTPSessionStoreBackend(os.Getenv("SESSION_STORE_URL"), os.Getenv("SESSION_STORE_TOKEN"))
}

func (b *HTTPSessionStoreBackend) Load() (*PersistedState, error) {
	req, err := http.NewRequest(http.MethodGet, b.URL, nil)
	if err != nil {
		return nil, err
	}
	b.authorize(req)
	resp, err := b.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("load remote session store: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		b.etag = strings.TrimSpace(resp.Header.Get("ETag"))
		return nil, os.ErrNotExist
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("load remote session store: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var sp PersistedState
	if err := json.Unmarshal(data, &sp); err != nil {
		return nil, fmt.Errorf("unmarshal remote session store: %w", err)
	}
	b.etag = strings.TrimSpace(resp.Header.Get("ETag"))
	return &sp, nil
}

func (b *HTTPSessionStoreBackend) Save(sp PersistedState) error {
	data, err := json.Marshal(sp)
	if err != nil {
		return fmt.Errorf("marshal remote session store: %w", err)
	}
	req, err := http.NewRequest(http.MethodPut, b.URL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.etag != "" {
		req.Header.Set("If-Match", b.etag)
	}
	b.authorize(req)
	resp, err := b.client().Do(req)
	if err != nil {
		return fmt.Errorf("save remote session store: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusPreconditionFailed {
		return fmt.Errorf("save remote session store: etag conflict")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("save remote session store: status %d", resp.StatusCode)
	}
	b.etag = strings.TrimSpace(resp.Header.Get("ETag"))
	return nil
}

func (b *HTTPSessionStoreBackend) Description() string {
	return "http:" + b.URL
}

func (b *HTTPSessionStoreBackend) authorize(req *http.Request) {
	if strings.TrimSpace(b.Token) != "" {
		req.Header.Set("Authorization", "Bearer "+b.Token)
	}
}

func (b *HTTPSessionStoreBackend) client() *http.Client {
	if b.Client != nil {
		return b.Client
	}
	return &http.Client{Timeout: 10 * time.Second}
}
