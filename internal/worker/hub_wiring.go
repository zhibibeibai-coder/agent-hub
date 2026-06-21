package worker

import (
	"context"
	"fmt"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/middleware"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/vault"
)

// WiringResult bundles everything needed after hub wiring.
type WiringResult struct {
	Hub                    *orchestrator.Hub
	Pool                   *Pool
	LLM                    *llm.Client
	RosterController       *WorkerRosterController
	RegistrationController *WorkerRegistrationController
	LaunchController       *WorkerLaunchController
	Banner                 string // startup banner line
}

func (w *WiringResult) StartWorkerRosterController(ctx context.Context) {
	w.StartWorkerDiscovery(ctx)
}

func (w *WiringResult) StartWorkerDiscovery(ctx context.Context) {
	if w == nil || w.RosterController == nil {
		if w != nil && w.RegistrationController != nil {
			w.RegistrationController.Start(ctx)
		}
		if w != nil && w.LaunchController != nil {
			w.LaunchController.Start(ctx)
		}
		return
	}
	w.RosterController.Start(ctx)
	if w.LaunchController != nil {
		w.LaunchController.Start(ctx)
	}
}

// WireHubAndPool creates the full orchestration stack.
// Use this from main.go instead of the inline wireHub.
func WireHubAndPool(cfg config.HubConfig, forceSandbox, noSandbox bool) *WiringResult {
	llmClient := llm.NewClient(cfg.LLM)
	c := coordinator.New(llmClient)
	engine := orchestrator.NewDAGEngine()

	registry := NewRegistry(llmClient, RegistryConfig{
		WorkerCount:   cfg.Hub.WorkerCount,
		PoolSize:      cfg.Hub.PoolSize,
		LBStrategy:    LBStrategy(cfg.Hub.LBStrategy),
		BackendPolicy: cfg.Hub.BackendPolicy,
		SandboxAPIURL: cfg.CubeSandbox.APIURL,
		SandboxAPIKey: cfg.CubeSandbox.APIKey,
		SandboxTplID:  cfg.CubeSandbox.TemplateID,
		ForceSandbox:  forceSandbox,
		NoSandbox:     noSandbox,
	})

	workers := registry.Workers()
	poolCfg := registry.PoolConfig()
	poolCfg.HarnessResolver = func(role string) harness.Harness {
		return ResolveHarness(llmClient, role)
	}
	poolCfg.SkillResolver = NewDefaultSkillResolver()
	poolCfg.MCPManager = selectMCPManager(cfg.MCP, cfg.Vault, registry.PrimaryBackend())
	poolCfg.LaunchRequests = NewJSONLWorkerLaunchRequestStore(cfg.WorkerLaunch.RequestPath)
	poolCfg.LaunchWait = cfg.WorkerLaunch.WaitTimeout
	pool := NewPool(workers, poolCfg)
	lifecycleController := NewWorkerLifecycleController(pool, registry)
	launchStatusStore := NewWorkerLaunchStatusStore(cfg.WorkerLaunch.StatusPath)
	onWorkerDiscoveryEvent := func(source string) func(event WorkerRosterEvent) {
		return func(event WorkerRosterEvent) {
			switch event.Kind {
			case "applied":
				fmt.Printf("[%s] applied %d worker(s) from %s\n", source, event.WorkerCount, event.Path)
			case "worker_retired", "worker_retire_pending", "worker_retire_failed":
				if event.Error != "" {
					fmt.Printf("[%s] %s from %s: %s\n", source, event.Kind, event.Path, event.Error)
				} else {
					fmt.Printf("[%s] %s from %s\n", source, event.Kind, event.Path)
				}
			case "error":
				fmt.Printf("[%s] %s error: %s\n", source, event.Path, event.Error)
			}
		}
	}
	rosterController := NewFileWorkerRosterController(lifecycleController, cfg.WorkerRoster, WithWorkerRosterEvents(onWorkerDiscoveryEvent("worker-roster")))
	registrationOpts := []WorkerRegistrationControllerOption{WithWorkerRegistrationEvents(onWorkerDiscoveryEvent("worker-registry"))}
	if launchStatusStore != nil {
		registrationOpts = append(registrationOpts, WithWorkerRegistrationLaunchStatusStore(launchStatusStore))
	}
	registrationController := NewFileWorkerRegistrationController(lifecycleController, cfg.WorkerRegistry, registrationOpts...)
	if registrationController != nil {
		rosterController = nil
	}
	launchOpts := []WorkerLaunchControllerOption{WithWorkerLaunchEvents(func(event WorkerLaunchEvent) {
		if event.Error != "" {
			fmt.Printf("[worker-launch] %s %s: %s\n", event.Kind, event.Request, event.Error)
		} else if event.Kind == "launched" {
			fmt.Printf("[worker-launch] launched %s\n", event.Request)
		}
	})}
	if launchStatusStore != nil {
		launchOpts = append(launchOpts, WithWorkerLaunchStatusStore(launchStatusStore))
	}
	launchController := NewWorkerLaunchController(
		cfg.WorkerLaunch.RequestPath,
		cfg.WorkerRegistry.PollInterval,
		selectWorkerLauncher(cfg, llmClient),
		launchOpts...,
	)
	engine.RegisterWorker(pool)
	engine.SetDefaultBackend(registry.PrimaryBackend())
	engine.SetRequireSandbox(registry.RequireSandbox())

	hub := orchestrator.NewHub(c, engine)
	hub.SetMemoryReviewer(coordinator.NewMemoryReviewer(llmClient))
	if cfg.RunLedger.Path != "" {
		if ledger, err := orchestrator.NewFileNodeRunLedger(cfg.RunLedger.Path); err == nil {
			hub.SetNodeRunLedger(ledger)
		} else {
			fmt.Printf("NodeRunLedger persistence unavailable (%v) - node runs remain in result/work orders only\n", err)
		}
	}
	if cfg.Session.URL != "" {
		backend, err := session.NewHTTPSessionStoreBackend(cfg.Session.URL, cfg.Session.Token)
		if err == nil {
			ss := session.NewStore()
			if enableErr := ss.EnablePersistenceBackend(backend); enableErr == nil {
				hub.SetSessionStore(ss)
			} else {
				fmt.Printf("Remote SessionStore persistence unavailable (%v) - using in-memory session tree\n", enableErr)
			}
		} else {
			fmt.Printf("Remote SessionStore persistence unavailable (%v) - using in-memory session tree\n", err)
		}
	} else if cfg.Session.Path != "" {
		if ss, err := session.NewDurableStore(cfg.Session.Path); err == nil {
			hub.SetSessionStore(ss)
		} else {
			fmt.Printf("SessionStore persistence unavailable (%v) - using in-memory session tree\n", err)
		}
	}

	if cfg.Memory.Dir != "" {
		memMgr, err := session.NewMemoryManager(cfg.Memory.Dir)
		if err == nil {
			hub.SetMemoryManager(memMgr)
		}
	}

	hub.SetMiddleware(
		middleware.LoggingMiddleware,
		middleware.TimeoutMiddleware(cfg.Hub.DefaultTimeout),
		middleware.RetryMiddleware(cfg.Hub.MaxRetries, cfg.Hub.RetryBaseBackoff),
		middleware.CostGuardMiddleware(cfg.Hub.MaxTokensPerTask),
	)

	banner := fmt.Sprintf("=== Agent Hub ===\nModels: MiMo=%v DeepSeek=%v Claude=%v GPT=%v\nWorkers: %d (%s, harness=coder/review/test/research/writing) | Pool: %d/%d [%s] | Roster: ",
		cfg.LLM.MiMoAPIKey != "", cfg.LLM.DeepSeekAPIKey != "", cfg.LLM.ClaudeAPIKey != "", cfg.LLM.GPTAPIKey != "",
		cfg.Hub.WorkerCount, registry.Type(), pool.Active(), pool.Size(), cfg.Hub.LBStrategy)
	for _, a := range c.Roster() {
		banner += fmt.Sprintf("%s(%s) ", a.Name, a.Role)
	}
	banner += "\n"

	return &WiringResult{Hub: hub, Pool: pool, LLM: llmClient, RosterController: rosterController, RegistrationController: registrationController, LaunchController: launchController, Banner: banner}
}

func selectWorkerLauncher(cfg config.HubConfig, llmClient *llm.Client) WorkerLauncher {
	var goroutineLauncher WorkerLauncher
	if heartbeatLauncher := NewRegistryHeartbeatLauncher(cfg.WorkerRegistry.Path); heartbeatLauncher != nil {
		goroutineLauncher = heartbeatLauncher
	}
	if workerProcessLauncher := NewWorkerProcessLauncher(cfg.WorkerProcess.QueuePath, cfg.WorkerRegistry.Path, cfg.WorkerProcess.StatusPath).
		WithAutoDaemon(cfg.WorkerProcess.AutoDaemon, cfg.WorkerProcess.ClaimTimeout); workerProcessLauncher != nil {
		goroutineLauncher = workerProcessLauncher
	}
	return NewBackendRoutingLauncher(
		goroutineLauncher,
		NewSandboxRegistryLauncher(cfg.WorkerRegistry.Path, NewSandboxWorker("sandbox-launch-probe", llmClient, SandboxConfig{
			APIURL: cfg.CubeSandbox.APIURL, APIKey: cfg.CubeSandbox.APIKey, TemplateID: cfg.CubeSandbox.TemplateID,
		})),
	)
}

func selectMCPManager(cfg config.MCPSettings, vaultCfg config.VaultSettings, backend types.BackendType) MCPManager {
	if !cfg.EnableLocalProcess {
		return nil
	}
	vaultBackend := selectVaultBackend(vaultCfg)
	if backend == types.BackendSandbox {
		return NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{
			Enabled:         true,
			AllowedCommands: cfg.AllowedCommands,
			StopTimeout:     cfg.StopTimeout,
			Vault:           vaultBackend,
		})
	}
	return NewLocalProcessMCPManager(LocalProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: cfg.AllowedCommands,
		StopTimeout:     cfg.StopTimeout,
		Vault:           vaultBackend,
	})
}

func selectVaultBackend(cfg config.VaultSettings) vault.Backend {
	if cfg.URL == "" {
		return nil
	}
	backend, err := vault.NewHTTPBackend(cfg.URL, cfg.Token)
	if err != nil {
		fmt.Printf("Vault backend unavailable (%v) - vault refs will fail closed\n", err)
		return nil
	}
	return backend
}
