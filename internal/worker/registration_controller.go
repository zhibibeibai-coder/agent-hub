package worker

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
)

type WorkerRegistrationController struct {
	lifecycle      *WorkerLifecycleController
	path           string
	pollInterval   time.Duration
	ttl            time.Duration
	clock          func() time.Time
	onEvent        func(WorkerRosterEvent)
	lastHash       []byte
	lastDesired    string
	desiredApplied bool
	launchStatus   *WorkerLaunchStatusStore
}

type WorkerRegistrationControllerOption func(*WorkerRegistrationController)

func WithWorkerRegistrationEvents(onEvent func(WorkerRosterEvent)) WorkerRegistrationControllerOption {
	return func(c *WorkerRegistrationController) {
		c.onEvent = onEvent
	}
}

func WithWorkerRegistrationClock(clock func() time.Time) WorkerRegistrationControllerOption {
	return func(c *WorkerRegistrationController) {
		if clock != nil {
			c.clock = clock
		}
	}
}

func WithWorkerRegistrationLaunchStatusStore(store *WorkerLaunchStatusStore) WorkerRegistrationControllerOption {
	return func(c *WorkerRegistrationController) {
		c.launchStatus = store
	}
}

func NewFileWorkerRegistrationController(lifecycle *WorkerLifecycleController, settings config.WorkerRegistrySettings, opts ...WorkerRegistrationControllerOption) *WorkerRegistrationController {
	path := strings.TrimSpace(settings.Path)
	if path == "" || lifecycle == nil {
		return nil
	}
	poll := settings.PollInterval
	if poll <= 0 {
		poll = 5 * time.Second
	}
	ttl := settings.TTL
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	controller := &WorkerRegistrationController{
		lifecycle:    lifecycle,
		path:         path,
		pollInterval: poll,
		ttl:          ttl,
		clock:        time.Now,
	}
	for _, opt := range opts {
		opt(controller)
	}
	return controller
}

func (c *WorkerRegistrationController) Start(ctx context.Context) {
	if c == nil {
		return
	}
	_ = c.Refresh(ctx)
	go c.Run(ctx)
}

func (c *WorkerRegistrationController) Run(ctx context.Context) {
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

func (c *WorkerRegistrationController) Refresh(ctx context.Context) error {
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
	desired, err := c.desiredFromRegistrations(data)
	if err != nil {
		c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: err.Error()})
		return err
	}
	if desired.Key == c.lastDesired && c.desiredApplied {
		c.lastHash = append(c.lastHash[:0], hash[:]...)
		events, err := c.lifecycle.DrainRetired(ctx)
		c.emitRosterEvents(events)
		if statusErr := c.recordLaunchLifecycle(ctx, desired, events); statusErr != nil {
			c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: statusErr.Error()})
			return statusErr
		}
		if err != nil {
			err = fmt.Errorf("drain retired workers: %w", err)
			c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: err.Error()})
			return err
		}
		return nil
	}
	events, err := c.lifecycle.ApplyDiscovered(ctx, desired.Settings)
	c.emitRosterEvents(events)
	if lifecycleApplied(events) {
		c.lastHash = append(c.lastHash[:0], hash[:]...)
		c.lastDesired = desired.Key
		c.desiredApplied = true
	}
	if statusErr := c.recordLaunchLifecycle(ctx, desired, events); statusErr != nil {
		c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: statusErr.Error()})
		return statusErr
	}
	if err != nil {
		err = fmt.Errorf("apply worker registrations: %w", err)
		c.emit(WorkerRosterEvent{Kind: "error", Path: c.path, Error: err.Error()})
		return err
	}
	return nil
}

type workerRegistrationDesired struct {
	Settings []config.WorkerSettings
	Key      string
	Live     map[string]fileWorkerRegistration
	Expired  map[string]fileWorkerRegistration
}

func (c *WorkerRegistrationController) desiredFromRegistrations(data []byte) (workerRegistrationDesired, error) {
	var doc fileWorkerRegistry
	if err := json.Unmarshal(data, &doc); err != nil {
		return workerRegistrationDesired{}, fmt.Errorf("parse worker registry: %w", err)
	}
	now := c.clock()
	workers := make([]config.WorkerSettings, 0, len(doc.Workers))
	seen := make(map[string]struct{}, len(doc.Workers))
	live := make(map[string]fileWorkerRegistration, len(doc.Workers))
	expired := make(map[string]fileWorkerRegistration)
	for _, registration := range doc.Workers {
		name := strings.TrimSpace(registration.Name)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		if registrationIsExpired(registration, now, c.ttl) {
			expired[name] = registration
			continue
		}
		if err := validateRegistrationContract(registration); err != nil {
			return workerRegistrationDesired{}, err
		}
		workerType := strings.ToLower(strings.TrimSpace(registration.Type))
		if workerType == "" {
			workerType = "auto"
		}
		if workerType == "worker-process" {
			live[name] = registration
			seen[name] = struct{}{}
			continue
		}
		workers = append(workers, workerSettingsFromRegistration(registration))
		live[name] = registration
		seen[name] = struct{}{}
	}
	sort.Slice(workers, func(i, j int) bool {
		return workers[i].Name < workers[j].Name
	})
	keyParts := make([]string, 0, len(workers))
	for _, worker := range workers {
		keyParts = append(keyParts, workerSettingsKeyPart(worker))
	}
	return workerRegistrationDesired{
		Settings: workers,
		Key:      strings.Join(keyParts, ","),
		Live:     live,
		Expired:  expired,
	}, nil
}

func (c *WorkerRegistrationController) emit(event WorkerRosterEvent) {
	if c.onEvent != nil {
		c.onEvent(event)
	}
}

func (c *WorkerRegistrationController) emitRosterEvents(events []WorkerLifecycleEvent) {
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

func (c *WorkerRegistrationController) recordLaunchLifecycle(ctx context.Context, desired workerRegistrationDesired, events []WorkerLifecycleEvent) error {
	if c.launchStatus == nil {
		return nil
	}
	for _, registration := range desired.Live {
		if strings.TrimSpace(registration.LaunchRequestID) == "" {
			continue
		}
		if err := c.launchStatus.MarkAdmitted(ctx, registration.LaunchRequestID, registration.Name, backendFromRegistration(registration)); err != nil {
			return err
		}
	}
	for _, event := range events {
		if strings.TrimSpace(event.WorkerName) == "" {
			continue
		}
		registration, ok := desired.Expired[event.WorkerName]
		if !ok || strings.TrimSpace(registration.LaunchRequestID) == "" {
			continue
		}
		backend := backendFromRegistration(registration)
		var err error
		switch event.Kind {
		case "retired":
			err = c.launchStatus.MarkRetired(ctx, registration.LaunchRequestID, registration.Name, backend)
		case "retire_pending":
			err = c.launchStatus.MarkRetiring(ctx, registration.LaunchRequestID, registration.Name, backend, errorFromLifecycleEvent(event))
		case "retire_failed":
			err = c.launchStatus.MarkRetireFailed(ctx, registration.LaunchRequestID, registration.Name, backend, errorFromLifecycleEvent(event))
		}
		if err != nil {
			return err
		}
	}
	return nil
}
