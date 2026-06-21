package worker

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/artifact"
	"github.com/zhibibeibai-coder/agent-hub/internal/gitops"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// Pool is a fixed-size worker pool with load-balanced task dispatch.
type Pool struct {
	workers          []orchestrator.Worker
	lb               LoadBalancer
	strategy         LBStrategy
	sem              chan struct{}
	pending          atomic.Int64
	inflight         map[string]*atomic.Int64
	harnessResolver  func(role string) harness.Harness
	skillResolver    harness.SkillResolver
	mcpManager       MCPManager
	artifactStore    artifact.StoreBackend
	launchRequests   WorkerLaunchRequestStore
	launchWait       time.Duration
	launchRequestSeq atomic.Int64
	mu               sync.RWMutex
	metrics          PoolMetrics
}

type PoolMetrics struct {
	TotalDispatched atomic.Int64
	TotalCompleted  atomic.Int64
	TotalFailed     atomic.Int64
	PeakQueueDepth  atomic.Int64
}

type PoolConfig struct {
	Size            int
	Strategy        LBStrategy
	QueueTimeout    time.Duration
	HarnessResolver func(role string) harness.Harness
	SkillResolver   harness.SkillResolver
	MCPManager      MCPManager
	ArtifactStore   artifact.StoreBackend
	LaunchRequests  WorkerLaunchRequestStore
	LaunchWait      time.Duration
}

func NewPool(workers []orchestrator.Worker, cfg PoolConfig) *Pool {
	workers = normalizeWorkers(workers)
	if cfg.Size <= 0 {
		cfg.Size = len(workers) * 2
	}
	if cfg.Size <= 0 {
		cfg.Size = 1
	}
	if cfg.QueueTimeout <= 0 {
		cfg.QueueTimeout = 5 * time.Minute
	}

	p := &Pool{
		workers:         workers,
		lb:              newLoadBalancer(cfg.Strategy, workers),
		sem:             make(chan struct{}, cfg.Size),
		inflight:        make(map[string]*atomic.Int64),
		harnessResolver: cfg.HarnessResolver,
		skillResolver:   cfg.SkillResolver,
		mcpManager:      cfg.MCPManager,
		artifactStore:   cfg.ArtifactStore,
		launchRequests:  cfg.LaunchRequests,
		launchWait:      cfg.LaunchWait,
		strategy:        cfg.Strategy,
	}
	if p.artifactStore == nil {
		p.artifactStore = artifact.NewLocalStoreBackend()
	}
	for _, w := range workers {
		p.inflight[w.Name()] = &atomic.Int64{}
	}
	return p
}

func (p *Pool) UpdateWorkers(workers []orchestrator.Worker) {
	if p == nil {
		return
	}
	workers = normalizeWorkers(workers)
	p.mu.Lock()
	defer p.mu.Unlock()

	p.workers = workers
	p.lb = newLoadBalancer(p.strategy, workers)
	if p.inflight == nil {
		p.inflight = make(map[string]*atomic.Int64)
	}
	active := make(map[string]struct{}, len(workers))
	for _, w := range workers {
		name := w.Name()
		active[name] = struct{}{}
		if _, ok := p.inflight[name]; !ok {
			p.inflight[name] = &atomic.Int64{}
		}
	}
	for name, counter := range p.inflight {
		if _, ok := active[name]; !ok && counter.Load() == 0 {
			delete(p.inflight, name)
		}
	}
}

func (p *Pool) Dispatch(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	p.metrics.TotalDispatched.Add(1)

	p.pending.Add(1)
	if d := p.pending.Load(); d > p.metrics.PeakQueueDepth.Load() {
		p.metrics.PeakQueueDepth.Store(d)
	}

	select {
	case p.sem <- struct{}{}:
		p.pending.Add(-1)
	case <-ctx.Done():
		p.pending.Add(-1)
		return types.Result{TaskID: spec.TaskID}, ctx.Err()
	}

	defer func() { <-p.sem }()

	worker := p.pickWorker(spec)
	if worker == nil {
		if spec.Backend != "" {
			launchRequestID := p.recordLaunchRequest(ctx, spec, fmt.Sprintf("no worker available for backend %s", spec.Backend))
			if worker = p.waitForLaunchedWorker(ctx, spec); worker == nil {
				return types.Result{TaskID: spec.TaskID}, noWorkerAvailableError(fmt.Sprintf("no worker available for backend %s", spec.Backend), launchRequestID)
			}
		} else {
			launchRequestID := p.recordLaunchRequest(ctx, spec, "no worker available")
			if worker = p.waitForLaunchedWorker(ctx, spec); worker == nil {
				return types.Result{TaskID: spec.TaskID}, noWorkerAvailableError("no worker available", launchRequestID)
			}
		}
	}

	var mcpContexts []harness.MCPContext
	var mcpTools []tools.Tool
	if !deferMCPRuntimeToWorker(worker) {
		launch := p.launchContractForSpec(spec, MaterializedCapabilities{})
		mcpStart := time.Now()
		mcpSession, acquiredContexts, acquiredTools, mcpErr := acquireMCPRuntimeForSpec(ctx, p.mcpManager, spec, spec.WorkspaceDir, spec.MCPServers)
		mcpContexts = acquiredContexts
		mcpTools = acquiredTools
		if mcpSession != nil {
			defer func() {
				if closeErr := mcpSession.Close(ctx); closeErr != nil {
					fmt.Printf("[mcp] release failed for task %s: %v\n", spec.TaskID, closeErr)
				}
			}()
		}
		if mcpErr != nil {
			fmt.Printf("[mcp] acquire failed for task %s: %v\n", spec.TaskID, mcpErr)
		}
		if requiredErr := requiredMCPRuntimeError(spec.MCPServers, mcpContexts, mcpErr); requiredErr != nil {
			p.metrics.TotalFailed.Add(1)
			return requiredMCPFailureResult(spec, launch, mcpStart, requiredErr), requiredErr
		}
	}
	initialMaterialized := p.materializeCapabilities(spec, mcpContexts, mcpTools)
	initialLaunch := p.launchContractForSpec(spec, initialMaterialized)
	var worktreeLease *gitops.WorktreeLease
	var worktreeErr error
	spec, initialLaunch, worktreeLease, worktreeErr = p.withWorktreeIsolation(ctx, spec, initialLaunch)
	if worktreeErr != nil {
		p.metrics.TotalFailed.Add(1)
		return capabilityFailureResult(spec, initialLaunch, time.Now(), worktreeErr), worktreeErr
	}
	materialized := p.materializeCapabilities(spec, mcpContexts, mcpTools)
	materialized.Skills = cloneSkillBindings(initialLaunch.Skills)
	materialized.SkillContext = cloneSkillContexts(initialMaterialized.SkillContext)
	materialized.MCPServers = cloneMCPServerBindings(initialLaunch.MCPServers)
	materialized.MCPContexts = cloneMCPContexts(initialLaunch.MCPContexts)
	launch := p.launchContractForSpec(spec, materialized)
	launch.Worktree = initialLaunch.Worktree
	if requiredErr := requiredSkillError(materialized.Skills, materialized.SkillContext); requiredErr != nil {
		p.metrics.TotalFailed.Add(1)
		res := requiredSkillFailureResult(spec, launch, time.Now(), requiredErr)
		res, requiredErr = finishWorktreeIsolation(ctx, worktreeLease, launch.Worktree, spec.NodeID, res, requiredErr)
		return res, requiredErr
	}
	worker = p.bindWorkerWithLaunch(worker, spec, materialized, launch)

	counter := p.workerInFlightCounter(worker.Name())
	counter.Add(1)
	defer counter.Add(-1)

	start := time.Now()
	res, err := worker.Execute(ctx, spec)
	res, err = finishWorktreeIsolation(ctx, worktreeLease, launch.Worktree, spec.NodeID, res, err)
	elapsed := time.Since(start)

	if err != nil {
		p.metrics.TotalFailed.Add(1)
	} else {
		p.metrics.TotalCompleted.Add(1)
	}

	p.lb.Feedback(worker.Name(), elapsed, err)

	return res, err
}

// Execute satisfies the Worker interface. Delegates to Dispatch.
func (p *Pool) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	return p.Dispatch(ctx, spec)
}

func (p *Pool) Name() string {
	return fmt.Sprintf("pool(%d/%d)", p.Active(), p.Size())
}

func (p *Pool) SupportsBackend(backend types.BackendType) bool {
	return p.hasRunnableWorkerForBackend(backend) || p.canRequestLaunchForBackend(backend)
}

func (p *Pool) Size() int         { return cap(p.sem) }
func (p *Pool) Active() int       { return len(p.sem) }
func (p *Pool) QueueDepth() int64 { return p.pending.Load() }
func (p *Pool) InFlight() map[string]int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make(map[string]int64, len(p.inflight))
	for name, c := range p.inflight {
		result[name] = c.Load()
	}
	return result
}
func (p *Pool) Metrics() PoolMetrics { return p.metrics }
func (p *Pool) Workers() []orchestrator.Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return append([]orchestrator.Worker(nil), p.workers...)
}

func (p *Pool) pickWorker(spec types.ExecutionSpec) orchestrator.Worker {
	p.mu.RLock()
	lb := p.lb
	candidates := append([]orchestrator.Worker(nil), p.workers...)
	p.mu.RUnlock()
	if lb == nil {
		return nil
	}
	worker := lb.Pick(spec)
	selectedDeclares, selectedSupports := workerBackendSupport(worker, spec.Backend)
	if selectedSupports && (selectedDeclares || spec.Backend == "") {
		return worker
	}
	for _, candidate := range candidates {
		declared, supported := workerBackendSupport(candidate, spec.Backend)
		if declared && supported {
			return candidate
		}
	}
	return nil
}

func (p *Pool) bindLaunchContract(worker orchestrator.Worker, spec types.ExecutionSpec) orchestrator.Worker {
	return p.bindLaunchContractWithMCPContexts(worker, spec, nil, nil)
}

func (p *Pool) bindLaunchContractWithMCPContexts(worker orchestrator.Worker, spec types.ExecutionSpec, mcpContexts []harness.MCPContext, mcpTools []tools.Tool) orchestrator.Worker {
	return p.bindLaunchContractWithMaterializedCapabilities(worker, spec, p.materializeCapabilities(spec, mcpContexts, mcpTools))
}

func (p *Pool) bindLaunchContractWithMaterializedCapabilities(worker orchestrator.Worker, spec types.ExecutionSpec, materialized MaterializedCapabilities) orchestrator.Worker {
	launch := p.launchContractForSpec(spec, materialized)
	return p.bindWorkerWithLaunch(worker, spec, materialized, launch)
}

func (p *Pool) materializeCapabilities(spec types.ExecutionSpec, mcpContexts []harness.MCPContext, mcpTools []tools.Tool) MaterializedCapabilities {
	return materializeCapabilities(spec, p.skillResolver, mcpContexts, mcpTools)
}

func (p *Pool) launchContractForSpec(spec types.ExecutionSpec, materialized MaterializedCapabilities) LaunchContract {
	return LaunchContract{
		Backend:              spec.Backend,
		WorkspaceDir:         spec.WorkspaceDir,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		SandboxTemplate:      spec.SandboxTemplate,
		RequireSandbox:       spec.RequireSandbox,
		SessionID:            spec.InputSessionID,
		InputCheckpointID:    spec.InputCheckpointID,
		ModelOverride:        spec.ModelOverride,
		ArtifactDir:          spec.ArtifactDir,
		ArtifactNamespace:    spec.ArtifactNamespace,
		ArtifactStore:        p.artifactStore,
		MemoryProposalPolicy: orDefaultPolicy(spec.MemoryProposalPolicy),
		Worktree:             spec.Worktree,
		Skills:               cloneSkillBindings(materialized.Skills),
		MCPServers:           cloneMCPServerBindings(materialized.MCPServers),
		MCPManager:           p.mcpManager,
		MCPContexts:          cloneMCPContexts(materialized.MCPContexts),
		AllowedToolNames:     append([]string(nil), spec.AllowedToolNames...),
		AllowedTools:         cloneTools(materialized.AllowedTools),
		Capabilities:         materialized.Capabilities,
		Timeout:              time.Duration(spec.TimeoutSeconds) * time.Second,
	}
}

func deferMCPRuntimeToWorker(worker orchestrator.Worker) bool {
	_, ok := worker.(*SandboxWorker)
	return ok
}

func workerBackendSupport(worker orchestrator.Worker, backend types.BackendType) (declared bool, supported bool) {
	if worker == nil {
		return false, false
	}
	if backend == "" {
		return true, true
	}
	capable, ok := worker.(orchestrator.BackendCapableWorker)
	if !ok {
		return false, false
	}
	return true, capable.SupportsBackend(backend)
}

func (p *Pool) workerInFlightCounter(name string) *atomic.Int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inflight == nil {
		p.inflight = make(map[string]*atomic.Int64)
	}
	counter := p.inflight[name]
	if counter == nil {
		counter = &atomic.Int64{}
		p.inflight[name] = counter
	}
	return counter
}

func normalizeWorkers(workers []orchestrator.Worker) []orchestrator.Worker {
	if len(workers) == 0 {
		return nil
	}
	normalized := make([]orchestrator.Worker, 0, len(workers))
	seen := make(map[string]struct{}, len(workers))
	for _, w := range workers {
		if w == nil || w.Name() == "" {
			continue
		}
		if _, ok := seen[w.Name()]; ok {
			continue
		}
		seen[w.Name()] = struct{}{}
		normalized = append(normalized, w)
	}
	return normalized
}

func orDefaultPolicy(policy string) string {
	if policy == "" {
		return "proposal_only"
	}
	return policy
}

func cloneSkillBindings(src []types.SkillBinding) []types.SkillBinding {
	if len(src) == 0 {
		return nil
	}
	dst := make([]types.SkillBinding, 0, len(src))
	for _, binding := range src {
		copied := binding
		if len(binding.Config) > 0 {
			copied.Config = make(map[string]any, len(binding.Config))
			for key, value := range binding.Config {
				copied.Config[key] = value
			}
		}
		dst = append(dst, copied)
	}
	return dst
}

func cloneMCPServerBindings(src []types.MCPServerBinding) []types.MCPServerBinding {
	if len(src) == 0 {
		return nil
	}
	dst := make([]types.MCPServerBinding, 0, len(src))
	for _, binding := range src {
		copied := binding
		if len(binding.Args) > 0 {
			copied.Args = append([]string(nil), binding.Args...)
		}
		if len(binding.Env) > 0 {
			copied.Env = make(map[string]string, len(binding.Env))
			for key, value := range binding.Env {
				copied.Env[key] = value
			}
		}
		dst = append(dst, copied)
	}
	return dst
}

func cloneSkillContexts(src []harness.SkillContext) []harness.SkillContext {
	if len(src) == 0 {
		return nil
	}
	dst := make([]harness.SkillContext, len(src))
	copy(dst, src)
	return dst
}

func cloneMCPContexts(src []harness.MCPContext) []harness.MCPContext {
	if len(src) == 0 {
		return nil
	}
	dst := make([]harness.MCPContext, 0, len(src))
	for _, ctx := range src {
		copied := ctx
		if len(ctx.Tools) > 0 {
			copied.Tools = append([]string(nil), ctx.Tools...)
		}
		dst = append(dst, copied)
	}
	return dst
}

func cloneTools(src []tools.Tool) []tools.Tool {
	if len(src) == 0 {
		return nil
	}
	dst := make([]tools.Tool, len(src))
	copy(dst, src)
	return dst
}
