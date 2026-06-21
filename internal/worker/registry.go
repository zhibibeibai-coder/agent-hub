package worker

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type toolRequirement struct {
	readFS          bool
	writeFS         bool
	writeSourceRepo bool
	executeCommands bool
	networkAccess   bool
}

var toolRequirements = map[string]toolRequirement{
	"read_file":  {readFS: true},
	"write_file": {writeFS: true},
	"git_diff":   {readFS: true},
}

// Registry decouples Worker type selection from main wiring.
type Registry struct {
	cfg            RegistryConfig
	client         *llm.Client
	workerType     string
	requireSandbox bool
}

type RegistryConfig struct {
	WorkerCount   int
	PoolSize      int
	LBStrategy    LBStrategy
	BackendPolicy string
	SandboxAPIURL string
	SandboxAPIKey string
	SandboxTplID  string
	ForceSandbox  bool
	NoSandbox     bool
}

func NewRegistry(client *llm.Client, cfg RegistryConfig) *Registry {
	r := &Registry{cfg: cfg, client: client, workerType: "goroutine"}

	if cfg.NoSandbox {
		return r
	}

	wantSandbox := cfg.ForceSandbox
	switch strings.ToLower(strings.TrimSpace(cfg.BackendPolicy)) {
	case "", "sandbox_first", "sandbox":
		wantSandbox = wantSandbox || (cfg.SandboxAPIURL != "" && cfg.SandboxTplID != "")
	case "sandbox_required":
		wantSandbox = true
		r.requireSandbox = true
	case "goroutine", "goroutine_only":
		wantSandbox = false
	}
	if cfg.ForceSandbox {
		r.requireSandbox = true
	}

	if wantSandbox {
		sc := SandboxConfig{APIURL: cfg.SandboxAPIURL, APIKey: cfg.SandboxAPIKey, TemplateID: cfg.SandboxTplID}
		testWorker := NewSandboxWorker("health-check", client, sc)
		if err := testWorker.HealthCheck(context.Background()); err != nil {
			if cfg.ForceSandbox || strings.EqualFold(cfg.BackendPolicy, "sandbox_required") {
				fmt.Fprintf(os.Stderr, "FATAL: --sandbox forced but CubeSandbox not available: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("CubeSandbox not available (%v) - fallback to goroutine workers\n", err)
		} else {
			r.workerType = "sandbox"
			fmt.Println("CubeSandbox connected - dynamic per-task MicroVM lifecycle enabled")
		}
	}

	return r
}

// Workers creates the configured worker instances.
func (r *Registry) Workers() []orchestrator.Worker {
	workers := make([]orchestrator.Worker, r.cfg.WorkerCount)
	for i := 0; i < r.cfg.WorkerCount; i++ {
		name := fmt.Sprintf("worker-%d", i+1)
		workers[i] = r.newWorker(name, r.workerType)
	}
	return workers
}

func (r *Registry) BuildWorkers(settings []config.WorkerSettings) ([]orchestrator.Worker, error) {
	if len(settings) == 0 {
		return nil, fmt.Errorf("worker roster is empty")
	}
	workers := make([]orchestrator.Worker, 0, len(settings))
	seen := make(map[string]struct{}, len(settings))
	for i, setting := range settings {
		name := strings.TrimSpace(setting.Name)
		if name == "" {
			name = fmt.Sprintf("worker-%d", i+1)
		}
		if _, ok := seen[name]; ok {
			continue
		}
		workerType := strings.ToLower(strings.TrimSpace(setting.Type))
		if workerType == "" || workerType == "auto" {
			workerType = r.workerType
		}
		w, err := r.newRosterWorker(name, workerType)
		if err != nil {
			return nil, err
		}
		w, err = workerWithContractVersion(w, setting.ContractVersion)
		if err != nil {
			return nil, err
		}
		seen[name] = struct{}{}
		workers = append(workers, w)
	}
	if len(workers) == 0 {
		return nil, fmt.Errorf("worker roster has no usable workers")
	}
	return workers, nil
}

func (r *Registry) newRosterWorker(name, workerType string) (orchestrator.Worker, error) {
	switch workerType {
	case "goroutine":
		if r.requireSandbox {
			return nil, fmt.Errorf("goroutine worker %q rejected because sandbox is required", name)
		}
		return r.newWorker(name, workerType), nil
	case "sandbox":
		if r.cfg.NoSandbox {
			return nil, fmt.Errorf("sandbox worker %q rejected because sandbox is disabled", name)
		}
		if strings.TrimSpace(r.cfg.SandboxAPIURL) == "" || strings.TrimSpace(r.cfg.SandboxTplID) == "" {
			return nil, fmt.Errorf("sandbox worker %q requires CubeSandbox API URL and template ID", name)
		}
		return r.newWorker(name, workerType), nil
	default:
		return nil, fmt.Errorf("unsupported worker type %q for %s", workerType, name)
	}
}

func (r *Registry) newWorker(name, workerType string) orchestrator.Worker {
	if workerType == "sandbox" {
		sc := SandboxConfig{APIURL: r.cfg.SandboxAPIURL, APIKey: r.cfg.SandboxAPIKey, TemplateID: r.cfg.SandboxTplID}
		return NewSandboxWorker(name, r.client, sc)
	}
	// Pool.Dispatch binds a formal harness from task.Agent.Role.
	// Missing harnesses fail closed instead of taking an in-process model-call path.
	return NewGoroutineWorker(name, r.client)
}

func workerWithContractVersion(worker orchestrator.Worker, version string) (orchestrator.Worker, error) {
	version = strings.TrimSpace(version)
	if version == "" {
		return worker, nil
	}
	if version != WorkerProcessContractV1 {
		return nil, fmt.Errorf("unsupported worker contract_version %q", version)
	}
	return NewWorkerProcessContractWorker(worker), nil
}

// Type returns the resolved worker type label.
func (r *Registry) Type() string { return r.workerType }

func (r *Registry) RequireSandbox() bool { return r.requireSandbox }

func (r *Registry) PrimaryBackend() types.BackendType {
	if r.workerType == "sandbox" {
		return types.BackendSandbox
	}
	return types.BackendGoroutine
}

// PoolConfig returns pool settings from registry config.
func (r *Registry) PoolConfig() PoolConfig {
	return PoolConfig{Size: r.cfg.PoolSize, Strategy: r.cfg.LBStrategy}
}

// ToolsFor resolves AgentSpec.Tools string names into concrete Tool instances.
// The workspace is needed by file-system tools (read_file, write_file, git_diff).
// Tools not registered in the global DefaultRegistry are silently skipped.
//
// The caller should further intersect with role capabilities for defense in depth.
func ToolsFor(toolNames []string, workspace string) []tools.Tool {
	reg := tools.NewRegistry()
	reg.Register(tools.NewReadFileTool(workspace))
	reg.Register(tools.NewWriteFileTool(workspace))
	reg.Register(tools.NewGitDiffTool(workspace))
	return reg.Resolve(toolNames)
}

// AllowedToolsFor resolves AgentSpec tool names and filters them through role capabilities.
// This enforces the runtime permission boundary: capabilities intersect AgentSpec.Tools.
func AllowedToolsFor(toolNames []string, workspace string, caps harness.Capabilities) []tools.Tool {
	var permitted []string
	for _, name := range toolNames {
		if toolAllowedByCapabilities(name, caps) {
			permitted = append(permitted, name)
			continue
		}
		fmt.Printf("[tools] filtered disallowed tool %q for capabilities %+v\n", name, caps)
	}
	return ToolsFor(permitted, workspace)
}

func toolAllowedByCapabilities(name string, caps harness.Capabilities) bool {
	req, ok := toolRequirements[name]
	if !ok {
		return false
	}
	if req.readFS && !caps.ReadFS {
		return false
	}
	if req.writeFS && !caps.WriteFS {
		return false
	}
	if req.writeSourceRepo && !caps.WriteSourceRepo {
		return false
	}
	if req.executeCommands && !caps.ExecuteCommands {
		return false
	}
	if req.networkAccess && !caps.NetworkAccess {
		return false
	}
	return true
}
