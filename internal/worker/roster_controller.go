package worker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
)

type WorkerRosterController struct {
	lifecycle    *WorkerLifecycleController
	path         string
	pollInterval time.Duration
	onEvent      func(WorkerRosterEvent)
	lastHash     []byte
}

type WorkerRosterEvent struct {
	Kind        string
	Path        string
	WorkerCount int
	Error       string
}

type WorkerRosterControllerOption func(*WorkerRosterController)

func WithWorkerRosterEvents(onEvent func(WorkerRosterEvent)) WorkerRosterControllerOption {
	return func(c *WorkerRosterController) {
		c.onEvent = onEvent
	}
}

func NewFileWorkerRosterController(lifecycle *WorkerLifecycleController, settings config.WorkerRosterSettings, opts ...WorkerRosterControllerOption) *WorkerRosterController {
	path := strings.TrimSpace(settings.Path)
	if path == "" || lifecycle == nil {
		return nil
	}
	poll := settings.PollInterval
	if poll <= 0 {
		poll = 5 * time.Second
	}
	controller := &WorkerRosterController{
		lifecycle:    lifecycle,
		path:         path,
		pollInterval: poll,
	}
	for _, opt := range opts {
		opt(controller)
	}
	return controller
}

func (c *WorkerRosterController) Start(ctx context.Context) {
	if c == nil {
		return
	}
	_ = c.Refresh(ctx)
	go c.Run(ctx)
}

func (c *WorkerRosterController) Run(ctx context.Context) {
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

func (c *WorkerRosterController) Refresh(ctx context.Context) error {
	if c == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: err.Error()})
		return err
	}
	hash := sha256.Sum256(data)
	if bytes.Equal(c.lastHash, hash[:]) {
		events, err := c.lifecycle.DrainRetired(ctx)
		c.emitRosterEvents(events)
		if err != nil {
			err = fmt.Errorf("drain retired workers: %w", err)
			c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: err.Error()})
			return err
		}
		return nil
	}
	var doc fileWorkerRoster
	if err := json.Unmarshal(data, &doc); err != nil {
		err = fmt.Errorf("parse worker roster: %w", err)
		c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: err.Error()})
		return err
	}
	events, err := c.lifecycle.Apply(ctx, doc.Workers)
	c.emitRosterEvents(events)
	if lifecycleApplied(events) {
		c.lastHash = append(c.lastHash[:0], hash[:]...)
	}
	if err != nil {
		err = fmt.Errorf("apply worker roster: %w", err)
		c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: err.Error()})
		return err
	}
	return nil
}

func (c *WorkerRosterController) emit(event WorkerRosterEvent) {
	if c.onEvent != nil {
		c.onEvent(event)
	}
}

func lifecycleApplied(events []WorkerLifecycleEvent) bool {
	for _, event := range events {
		if event.Kind == "applied" {
			return true
		}
	}
	return false
}

type fileWorkerRoster struct {
	Workers []config.WorkerSettings `json:"workers"`
}

func (c *WorkerRosterController) emitRosterEvents(events []WorkerLifecycleEvent) {
	for _, event := range events {
		rosterEvent := WorkerRosterEvent{
			Kind:        event.Kind,
			Path:        c.path,
			WorkerCount: event.WorkerCount,
			Error:       event.Error,
		}
		if rosterEvent.Kind == "applied" {
			c.emit(rosterEvent)
		}
		if rosterEvent.Kind == "retired" || rosterEvent.Kind == "retire_pending" || rosterEvent.Kind == "retire_failed" {
			rosterEvent.Kind = "worker_" + rosterEvent.Kind
			c.emit(rosterEvent)
		}
	}
}
