package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type workerProcessDaemonOptions struct {
	QueuePath    string
	RegistryPath string
	StatusPath   string
	DrainPath    string
	WorkerName   string
	Backend      string
	Poll         time.Duration
	ClaimTimeout time.Duration
	Once         bool
}

func runWorkerProcessDaemonCLI(ctx context.Context, opts workerProcessDaemonOptions) error {
	opts = defaultWorkerProcessDaemonOptions(opts)
	backend, err := parseWorkerProcessBackend(opts.Backend)
	if err != nil {
		return err
	}
	queue := worker.NewFileWorkerProcessQueue(opts.QueuePath).WithClaimTimeout(opts.ClaimTimeout)
	daemon := worker.WorkerProcessDaemon{
		Worker:       worker.NewLocalWorkerProcessWorker(opts.WorkerName, backend),
		Queue:        queue,
		RegistryPath: opts.RegistryPath,
		StatusPath:   opts.StatusPath,
		DrainPath:    opts.DrainPath,
		Backend:      backend,
	}
	if opts.Once {
		_, err := daemon.RunOnce(ctx)
		return err
	}
	ticker := time.NewTicker(opts.Poll)
	defer ticker.Stop()
	defer daemon.Retire(context.Background())
	for {
		ran, err := daemon.RunOnce(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if workerProcessDrainRequested(opts.DrainPath) {
				return nil
			}
		}
		if !ran && workerProcessDrainRequested(opts.DrainPath) {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func workerProcessDrainRequested(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func defaultWorkerProcessDaemonOptions(opts workerProcessDaemonOptions) workerProcessDaemonOptions {
	if strings.TrimSpace(opts.QueuePath) == "" {
		opts.QueuePath = filepath.Join("memory-stores", "worker-process-tasks.json")
	}
	if strings.TrimSpace(opts.RegistryPath) == "" {
		opts.RegistryPath = filepath.Join("memory-stores", "worker-process-registry.json")
	}
	if strings.TrimSpace(opts.StatusPath) == "" {
		opts.StatusPath = filepath.Join("memory-stores", "worker-process-status.json")
	}
	if strings.TrimSpace(opts.WorkerName) == "" {
		opts.WorkerName = "worker-process-local"
	}
	if strings.TrimSpace(opts.Backend) == "" {
		opts.Backend = string(types.BackendSandbox)
	}
	if opts.Poll <= 0 {
		opts.Poll = time.Second
	}
	return opts
}

func parseWorkerProcessBackend(raw string) (types.BackendType, error) {
	switch types.BackendType(strings.TrimSpace(raw)) {
	case types.BackendSandbox:
		return types.BackendSandbox, nil
	case types.BackendGoroutine:
		return types.BackendGoroutine, nil
	default:
		return "", fmt.Errorf("unsupported worker-process backend %q", raw)
	}
}
