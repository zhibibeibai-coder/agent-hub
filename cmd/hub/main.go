package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/pipeline"
	"github.com/zhibibeibai-coder/agent-hub/internal/scheduler"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

var (
	serveAddr              = flag.String("serve", "", "Start HTTP monitor server (e.g. :9090)")
	outputFile             = flag.String("output", "", "Write execution state to JSON file")
	receptionist           = flag.Bool("receptionist", false, "Start the persistent receptionist swarm shell")
	workOrderDaemon        = flag.Bool("work-order-daemon", false, "Run the background work order daemon for queued receptionist tasks")
	workOrderOutbox        = flag.String("work-order-outbox", "", "Append work-order notification events to a JSONL outbox while --work-order-daemon runs")
	workOrderCursor        = flag.String("work-order-outbox-cursor", "", "Cursor file for --work-order-outbox")
	workOrderWebhook       = flag.String("work-order-webhook", "", "POST work-order notification events to a webhook while --work-order-daemon runs")
	workOrderWebhookCursor = flag.String("work-order-webhook-cursor", "", "Cursor file for --work-order-webhook")
	workOrderPoll          = flag.Duration("work-order-outbox-poll", 5*time.Second, "Poll interval for --work-order-outbox")
	workOrderStatus        = flag.String("work-order-status-file", "", "Write work-order daemon status JSON while --work-order-daemon runs")
	statusPoll             = flag.Duration("work-order-status-poll", 5*time.Second, "Poll interval for --work-order-status-file")
	workerProcessDaemon    = flag.Bool("worker-process-daemon", false, "Run a local worker-process daemon against a file-backed queue")
	workerProcessOnce      = flag.Bool("worker-process-once", false, "Process at most one worker-process task and exit")
	workerProcessQueue     = flag.String("worker-process-queue", "", "Worker-process task queue JSON path")
	workerProcessRegistry  = flag.String("worker-process-registry", "", "Worker-process registry JSON path")
	workerProcessStatus    = flag.String("worker-process-status", "", "Worker-process status JSON path")
	workerProcessDrain     = flag.String("worker-process-drain", "", "Worker-process drain signal file path")
	workerProcessName      = flag.String("worker-process-name", "worker-process-local", "Worker-process daemon worker name")
	workerProcessBackend   = flag.String("worker-process-backend", "sandbox", "Worker-process backend label: sandbox or goroutine")
	workerProcessPoll      = flag.Duration("worker-process-poll", time.Second, "Poll interval for --worker-process-daemon")
	workerProcessClaimTTL  = flag.Duration("worker-process-claim-timeout", 0, "Reclaim claimed worker-process tasks older than this duration")
	daemonMode             = flag.Bool("daemon", false, "Run as scheduler daemon")
	scheduleCfg            = flag.String("schedule", "schedule.yaml", "Schedule config path")
	pipelineCfg            = flag.String("pipeline", "", "Run a pipeline (e.g. pipelines/science-paper.yaml)")
	showSessions           = flag.Bool("sessions", false, "Show session tree from last run")
	forkSession            = flag.String("fork", "", "Fork a new session from a snapshot ID")
	forkGoal               = flag.String("goal", "", "Goal for forked session (used with --fork)")
	forceSandbox           = flag.Bool("sandbox", false, "Force CubeSandbox mode")
	noSandbox              = flag.Bool("no-sandbox", false, "Force goroutine worker")
	watchMode              = flag.String("watch", "", "Watch directory for changes and run pipeline")
	watchDebounce          = flag.Duration("debounce", 500*time.Millisecond, "Debounce duration for --watch")
)

var liveState struct {
	sync.RWMutex
	data *orchestrator.RunResult
	pool *worker.Pool
	hub  *orchestrator.Hub
}

func main() {
	flag.Parse()

	if *serveAddr != "" {
		startMonitorServer(*serveAddr)
		return
	}
	if *showSessions {
		cmdShowSessions()
		return
	}
	if *forkSession != "" {
		cmdFork(*forkSession, *forkGoal)
		return
	}
	if *daemonMode {
		cfg, _ := config.LoadFromEnv()
		_ = scheduler.Daemon(*scheduleCfg, cfg)
		return
	}
	if *pipelineCfg != "" && *watchMode == "" {
		runPipeline(*pipelineCfg)
		return
	}
	if *workerProcessDaemon {
		ctx, cancel := signalContext()
		defer cancel()
		if err := runWorkerProcessDaemonCLI(ctx, workerProcessDaemonOptions{
			QueuePath:    *workerProcessQueue,
			RegistryPath: *workerProcessRegistry,
			StatusPath:   *workerProcessStatus,
			DrainPath:    *workerProcessDrain,
			WorkerName:   *workerProcessName,
			Backend:      *workerProcessBackend,
			Poll:         *workerProcessPoll,
			ClaimTimeout: *workerProcessClaimTTL,
			Once:         *workerProcessOnce,
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Worker process daemon error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.LoadFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	wired := worker.WireHubAndPool(cfg, *forceSandbox, *noSandbox)
	hub, pool, llmClient := wired.Hub, wired.Pool, wired.LLM
	fmt.Print(wired.Banner)

	if *receptionist {
		wired.StartWorkerRosterController(context.Background())
		runReceptionistShell(hub, pool, llmClient)
		return
	}
	if *workOrderDaemon {
		ctx, cancel := signalContext()
		defer cancel()
		wired.StartWorkerRosterController(ctx)
		runReceptionistDaemon(ctx, hub, pool, llmClient, receptionistDaemonOptions{
			OutboxPath:        *workOrderOutbox,
			OutboxCursorPath:  *workOrderCursor,
			WebhookURL:        *workOrderWebhook,
			WebhookCursorPath: *workOrderWebhookCursor,
			NotificationPoll:  *workOrderPoll,
			StatusPath:        *workOrderStatus,
			StatusPoll:        *statusPoll,
		})
		return
	}

	ctx, cancel := signalContext()
	defer cancel()
	wired.StartWorkerRosterController(ctx)

	if *watchMode != "" {
		runWatchMode(*watchMode, *pipelineCfg, *watchDebounce, hub)
		return
	}

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Usage: agent-hub [flags] \"<research goal>\"\nFlags: --serve/--pipeline/--sessions/--fork/--daemon/--watch\n")
		fmt.Fprintf(os.Stderr, "Receptionist: --receptionist starts the natural-language desk; --work-order-daemon continues queued work orders in the background; --work-order-outbox writes daemon events to JSONL; --work-order-webhook posts daemon events; --work-order-status-file writes daemon status JSON.\n")
		os.Exit(1)
	}
	goal := flag.Arg(0)

	fmt.Printf("\n=== Goal: %s ===\n\n", goal)
	result, err := hub.Run(ctx, goal)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %v\n", err)
		os.Exit(1)
	}

	liveState.Lock()
	liveState.data, liveState.pool, liveState.hub = result, pool, hub
	liveState.Unlock()

	printReport(result)
	printSummary(result, llmClient, pool, hub, goal)
	if cfg.Session.Path != "" {
		_ = hub.SessionStore().Save(cfg.Session.Path)
	}

	if *outputFile != "" {
		exportJSON(*outputFile, result, llmClient, pool, hub)
	}
}

func wireHub(cfg config.HubConfig) (*orchestrator.Hub, *worker.Pool, *llm.Client) {
	w := worker.WireHubAndPool(cfg, *forceSandbox, *noSandbox)
	fmt.Print(w.Banner)
	return w.Hub, w.Pool, w.LLM
}

func signalContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\nInterrupted.")
		cancel()
	}()
	return ctx, cancel
}

func startMonitorServer(addr string) {
	http.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		liveState.RLock()
		defer liveState.RUnlock()
		if liveState.data == nil {
			fmt.Fprintf(w, `{"status":"idle"}`)
			return
		}
		_ = jsonNewEncoder(w).Encode(liveState.data)
	})
	fmt.Printf("Monitor server listening on %s\n", addr)
	_ = http.ListenAndServe(addr, nil)
}

func runPipeline(configPath string) {
	goal := flag.Arg(0)
	if goal == "" {
		fmt.Fprintf(os.Stderr, "Usage: agent-hub --pipeline pipelines/science-paper.yaml \"topic\"\n")
		os.Exit(1)
	}

	cfg, err := config.LoadFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Read pipeline config: %v\n", err)
		os.Exit(1)
	}

	var p pipeline.Pipeline
	if err := yaml.Unmarshal(data, &p); err != nil {
		fmt.Fprintf(os.Stderr, "Parse pipeline config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("=== Pipeline: %s (%d stages) ===\n", p.Name, len(p.Stages))
	for _, s := range p.Stages {
		fmt.Printf("  %s: %s\n", s.Name, s.Description)
	}

	hub, _, llmClient := wireHub(cfg)
	for i, stage := range p.Stages {
		if stage.Name == "research" {
			if dagData, err := os.ReadFile("pipelines/dags/three-way-research.yaml"); err == nil {
				var dag types.DAG
				if yaml.Unmarshal(dagData, &dag) == nil {
					p.Stages[i].DAG = &dag
				}
			}
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	coord := coordinator.New(llmClient)
	result, err := pipeline.NewEngine(hub, llmClient, coord).Run(ctx, &p, goal)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %v\n", err)
		os.Exit(1)
	}

	printPipelineResult(result, len(p.Stages))
	if cfg.Session.Path != "" {
		_ = hub.SessionStore().Save(cfg.Session.Path)
	}
}
