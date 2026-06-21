package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	WorkerProcessClaimPath    = "/worker-process/claim"
	WorkerProcessCompletePath = "/worker-process/complete"
)

func NewWorkerProcessExchangeHandler(exchange WorkerProcessTaskExchange) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(WorkerProcessClaimPath, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req WorkerProcessClaimRequest
		if err := decodeWorkerProcessExchangeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := exchange.Claim(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeWorkerProcessExchangeJSON(w, http.StatusOK, resp)
	})
	mux.HandleFunc(WorkerProcessCompletePath, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req WorkerProcessCompleteRequest
		if err := decodeWorkerProcessExchangeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := exchange.Complete(r.Context(), req); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func NewAuthenticatedWorkerProcessExchangeHandler(exchange WorkerProcessTaskExchange, token string) http.Handler {
	handler := NewWorkerProcessExchangeHandler(exchange)
	token = strings.TrimSpace(token)
	if token == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "worker process exchange token is required", http.StatusUnauthorized)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized worker process exchange", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	})
}

type HTTPWorkerProcessExchangeClient struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewHTTPWorkerProcessExchangeClient(baseURL string, client *http.Client) *HTTPWorkerProcessExchangeClient {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPWorkerProcessExchangeClient{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		HTTPClient: client,
	}
}

func (c *HTTPWorkerProcessExchangeClient) WithToken(token string) *HTTPWorkerProcessExchangeClient {
	if c == nil {
		return nil
	}
	clone := *c
	clone.Token = strings.TrimSpace(token)
	return &clone
}

func (c *HTTPWorkerProcessExchangeClient) Claim(ctx context.Context, req WorkerProcessClaimRequest) (WorkerProcessClaimResponse, error) {
	var resp WorkerProcessClaimResponse
	if err := c.post(ctx, WorkerProcessClaimPath, req, &resp); err != nil {
		return WorkerProcessClaimResponse{}, err
	}
	return resp, nil
}

func (c *HTTPWorkerProcessExchangeClient) Complete(ctx context.Context, req WorkerProcessCompleteRequest) error {
	return c.post(ctx, WorkerProcessCompletePath, req, nil)
}

func (c *HTTPWorkerProcessExchangeClient) post(ctx context.Context, path string, body any, out any) error {
	if c == nil || strings.TrimSpace(c.BaseURL) == "" {
		return fmt.Errorf("worker process exchange client requires base url")
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(c.Token) != "" {
		httpReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.Token))
	}
	httpResp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(httpResp.Body, 4096))
		return fmt.Errorf("worker process exchange http %d: %s", httpResp.StatusCode, strings.TrimSpace(string(msg)))
	}
	if out == nil || httpResp.StatusCode == http.StatusNoContent {
		return nil
	}
	return json.NewDecoder(httpResp.Body).Decode(out)
}

func decodeWorkerProcessExchangeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeWorkerProcessExchangeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
