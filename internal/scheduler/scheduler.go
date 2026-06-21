// Package scheduler provides cron-based task scheduling for agent-hub.
// Runs as --daemon: reads schedule.yaml, fires on cron, and lets the coordinator
// review any worker memory proposals before durable writes.
package scheduler

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/middleware"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

// 鈹€鈹€鈹€ Config 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// ScheduleConfig is the top-level schedule configuration.
type ScheduleConfig struct {
	Tasks []ScheduledTask `yaml:"tasks"`
}

// ScheduledTask defines one recurring task.
type ScheduledTask struct {
	Name    string `yaml:"name"`
	Cron    string `yaml:"cron"` // 5-field: min hour dom month dow
	Goal    string `yaml:"goal"` // research goal passed to Coordinator
	Enabled bool   `yaml:"enabled"`
	MaxRuns int    `yaml:"max_runs"` // 0 = unlimited
}

// 鈹€鈹€鈹€ Daemon 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// Daemon runs the scheduler loop. Blocks until SIGINT/SIGTERM.
func Daemon(schedulePath string, hubCfg config.HubConfig) error {
	data, err := os.ReadFile(schedulePath)
	if err != nil {
		return fmt.Errorf("read schedule: %w", err)
	}
	var sc ScheduleConfig
	if err := yaml.Unmarshal(data, &sc); err != nil {
		return fmt.Errorf("parse schedule: %w", err)
	}

	enabled := make([]ScheduledTask, 0)
	for _, t := range sc.Tasks {
		if t.Enabled {
			enabled = append(enabled, t)
		}
	}
	if len(enabled) == 0 {
		return fmt.Errorf("no enabled tasks in %s", schedulePath)
	}

	fmt.Printf("=== Agent Hub Scheduler ===\n")
	fmt.Printf("Loaded %d tasks:\n", len(enabled))
	for _, t := range enabled {
		next, err := nextFire(t.Cron, time.Now())
		if err != nil {
			fmt.Printf("  [%s] ERROR: %v\n", t.Name, err)
			continue
		}
		fmt.Printf("  [%s] %s 鈫?next: %s\n", t.Name, t.Cron, next.Format("15:04:05"))
	}
	fmt.Println()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Track run counts
	runCount := make(map[string]int)
	var mu sync.Mutex

	// Initial fire for each task
	type taskFire struct {
		task     ScheduledTask
		nextFire time.Time
	}
	var fires []taskFire
	for _, t := range enabled {
		next, err := nextFire(t.Cron, time.Now())
		if err != nil {
			continue
		}
		fires = append(fires, taskFire{task: t, nextFire: next})
	}

	for {
		// Find the next task to fire
		if len(fires) == 0 {
			fmt.Println("All tasks completed. Daemon exiting.")
			return nil
		}

		sort.Slice(fires, func(i, j int) bool {
			return fires[i].nextFire.Before(fires[j].nextFire)
		})

		next := fires[0]
		waitDuration := time.Until(next.nextFire)
		if waitDuration < 0 {
			waitDuration = 0
		}

		fmt.Printf("[daemon] Next: [%s] at %s (in %v)\n",
			next.task.Name, next.nextFire.Format("2006-01-02 15:04:05"),
			waitDuration.Round(time.Second))

		select {
		case <-sigCh:
			fmt.Println("\n[daemon] Shutting down...")
			return nil
		case <-time.After(waitDuration):
			// Fire the task
			mu.Lock()
			runCount[next.task.Name]++
			count := runCount[next.task.Name]
			mu.Unlock()

			if next.task.MaxRuns > 0 && count >= next.task.MaxRuns {
				fmt.Printf("[daemon] [%s] max runs (%d) reached 鈥?removing from schedule\n",
					next.task.Name, next.task.MaxRuns)
				fires = fires[1:]
				continue
			}

			go executeTask(ctx, next.task, hubCfg, count)

			// Reschedule
			nextFire, err := nextFire(next.task.Cron, time.Now())
			if err != nil {
				fires = fires[1:]
				continue
			}
			fires[0].nextFire = nextFire
		}
	}
}

// 鈹€鈹€鈹€ Task Execution 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func executeTask(ctx context.Context, task ScheduledTask, hubCfg config.HubConfig, runNumber int) {
	log.Printf("[%s] Run #%d starting: %s", task.Name, runNumber, task.Goal)

	llmClient := llm.NewClient(hubCfg.LLM)
	c := coordinator.New(llmClient)
	engine := orchestrator.NewDAGEngine()

	workers := make([]orchestrator.Worker, hubCfg.Hub.WorkerCount)
	for i := 0; i < hubCfg.Hub.WorkerCount; i++ {
		name := fmt.Sprintf("worker-%d", i+1)
		workers[i] = worker.NewGoroutineWorker(name, llmClient)
	}
	pool := worker.NewPool(workers, worker.PoolConfig{
		Size:     hubCfg.Hub.PoolSize,
		Strategy: worker.LBStrategy(hubCfg.Hub.LBStrategy),
	})
	engine.RegisterWorker(pool)

	hub := orchestrator.NewHub(c, engine)

	if hubCfg.Memory.Dir != "" {
		memMgr, err := session.NewMemoryManager(hubCfg.Memory.Dir)
		if err == nil {
			hub.SetMemoryManager(memMgr)
			hub.SetMemoryReviewer(coordinator.NewMemoryReviewer(llmClient))
		}
	}

	hub.SetMiddleware(
		middleware.LoggingMiddleware,
		middleware.TimeoutMiddleware(hubCfg.Hub.DefaultTimeout),
		middleware.RetryMiddleware(hubCfg.Hub.MaxRetries, hubCfg.Hub.RetryBaseBackoff),
		middleware.CostGuardMiddleware(hubCfg.Hub.MaxTokensPerTask),
	)

	result, err := hub.Run(ctx, task.Goal)
	if err != nil {
		log.Printf("[%s] Run #%d FAILED: %v", task.Name, runNumber, err)
		return
	}

	log.Printf("[%s] Run #%d completed: %d nodes, %d errors",
		task.Name, runNumber, len(result.NodeOutput), len(result.Errors))
}

// 鈹€鈹€鈹€ Cron Parser 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func sanitize(s string) string {
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "/", "-")
	if len(s) > 60 {
		s = s[:60]
	}
	return s
}
