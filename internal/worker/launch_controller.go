package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type WorkerLauncher interface {
	LaunchWorker(context.Context, WorkerLaunchRequest) error
}

type WorkerLaunchController struct {
	path         string
	pollInterval time.Duration
	launcher     WorkerLauncher
	onEvent      func(WorkerLaunchEvent)
	processed    map[string]struct{}
	status       *WorkerLaunchStatusStore
}

type WorkerLaunchEvent struct {
	Kind    string
	Path    string
	Request string
	Error   string
}

type WorkerLaunchControllerOption func(*WorkerLaunchController)

func WithWorkerLaunchEvents(onEvent func(WorkerLaunchEvent)) WorkerLaunchControllerOption {
	return func(c *WorkerLaunchController) {
		c.onEvent = onEvent
	}
}

func WithWorkerLaunchStatus(path string) WorkerLaunchControllerOption {
	return func(c *WorkerLaunchController) {
		c.status = NewWorkerLaunchStatusStore(path)
	}
}

func WithWorkerLaunchStatusStore(store *WorkerLaunchStatusStore) WorkerLaunchControllerOption {
	return func(c *WorkerLaunchController) {
		c.status = store
	}
}

func NewWorkerLaunchController(path string, poll time.Duration, launcher WorkerLauncher, opts ...WorkerLaunchControllerOption) *WorkerLaunchController {
	path = strings.TrimSpace(path)
	if path == "" || launcher == nil {
		return nil
	}
	if poll <= 0 {
		poll = 5 * time.Second
	}
	controller := &WorkerLaunchController{path: path, pollInterval: poll, launcher: launcher, processed: make(map[string]struct{})}
	for _, opt := range opts {
		opt(controller)
	}
	if err := controller.loadStatus(); err != nil {
		controller.emit(WorkerLaunchEvent{Kind: "error", Path: path, Error: err.Error()})
	}
	return controller
}

func (c *WorkerLaunchController) Start(ctx context.Context) {
	if c == nil {
		return
	}
	_ = c.Refresh(ctx)
	go c.Run(ctx)
}

func (c *WorkerLaunchController) Run(ctx context.Context) {
	if c == nil {
		return
	}
	ticker := time.NewTicker(c.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = c.Refresh(ctx)
		}
	}
}

func (c *WorkerLaunchController) Refresh(ctx context.Context) error {
	if c == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	requests, err := readWorkerLaunchRequests(c.path)
	if err != nil {
		c.emit(WorkerLaunchEvent{Kind: "error", Path: c.path, Error: err.Error()})
		return err
	}
	var refreshErr error
	for _, req := range requests {
		if _, ok := c.processed[req.ID]; ok {
			continue
		}
		if err := c.markLaunchAttempt(ctx, req); err != nil {
			c.emit(WorkerLaunchEvent{Kind: "error", Path: c.path, Request: req.ID, Error: err.Error()})
			if refreshErr == nil {
				refreshErr = err
			}
			continue
		}
		if err := c.launcher.LaunchWorker(ctx, req); err != nil {
			err = fmt.Errorf("launch worker for %s: %w", req.ID, err)
			_ = c.markLaunchFailed(ctx, req, err)
			c.emit(WorkerLaunchEvent{Kind: "launch_failed", Path: c.path, Request: req.ID, Error: err.Error()})
			if refreshErr == nil {
				refreshErr = err
			}
			continue
		}
		if err := c.markLaunchSucceeded(ctx, req); err != nil {
			c.emit(WorkerLaunchEvent{Kind: "error", Path: c.path, Request: req.ID, Error: err.Error()})
			if refreshErr == nil {
				refreshErr = err
			}
			continue
		}
		if err := c.markProcessed(ctx, req); err != nil {
			c.emit(WorkerLaunchEvent{Kind: "error", Path: c.path, Request: req.ID, Error: err.Error()})
			if refreshErr == nil {
				refreshErr = err
			}
			continue
		}
		c.emit(WorkerLaunchEvent{Kind: "launched", Path: c.path, Request: req.ID})
	}
	return refreshErr
}

func readWorkerLaunchRequests(path string) ([]WorkerLaunchRequest, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var requests []WorkerLaunchRequest
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req WorkerLaunchRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			return nil, fmt.Errorf("parse launch request: %w", err)
		}
		requests = append(requests, req)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return requests, nil
}

func (c *WorkerLaunchController) emit(event WorkerLaunchEvent) {
	if c.onEvent != nil {
		c.onEvent(event)
	}
}
