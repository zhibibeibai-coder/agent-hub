// Package watchrunner bridges file watcher events to pipeline execution.
package watchrunner

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/watcher"
)

// Runner connects a watcher to a pipeline engine.
type Runner struct {
	hub     *orchestrator.Hub
	mu      sync.Mutex
	running bool
	pending bool
}

var watchEvents = watcher.Watch

// NewRunner creates a watch runner.
func NewRunner(hub *orchestrator.Hub) *Runner {
	return &Runner{hub: hub}
}

// Run starts the watch loop. Blocks until ctx is cancelled.
func (r *Runner) Run(ctx context.Context, watcherOpts watcher.Options, pipelinePath string) error {
	eventCh, err := watchEvents(ctx, watcherOpts)
	if err != nil {
		return fmt.Errorf("start watcher: %w", err)
	}

	log.Printf("[watchrunner] watching %s (debounce: %v), pipeline: %s",
		watcherOpts.Root, watcherOpts.Debounce, pipelinePath)
	fmt.Printf("Watching %s for changes... (debounce: %v, pipeline: %s)\nCtrl+C to stop\n\n",
		watcherOpts.Root, watcherOpts.Debounce, pipelinePath)

	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-eventCh:
			if !ok {
				return nil
			}
			log.Printf("[watchrunner] change: %s (%s)", ev.Path, ev.Op)
			fmt.Printf("Change: %s -> triggering pipeline...\n", ev.Path)
			go r.trigger(pipelinePath)
		}
	}
}

func (r *Runner) trigger(pipelinePath string) {
	r.mu.Lock()
	if r.running {
		r.pending = true
		r.mu.Unlock()
		fmt.Println("Pipeline already running, queued re-run")
		return
	}
	r.running = true
	r.mu.Unlock()

	r.execute(pipelinePath)

	r.mu.Lock()
	hasPending := r.pending
	r.pending = false
	r.running = false
	r.mu.Unlock()

	if hasPending {
		fmt.Println("Executing queued re-run...")
		r.mu.Lock()
		r.running = true
		r.mu.Unlock()
		r.execute(pipelinePath)
		r.mu.Lock()
		r.running = false
		r.mu.Unlock()
	}
}

func (r *Runner) execute(pipelinePath string) {
	dag, err := LoadDAGFromYAML(pipelinePath)
	if err != nil {
		log.Printf("[watchrunner] load pipeline: %v", err)
		fmt.Printf("Pipeline load error: %v\n", err)
		return
	}

	result, err := r.hub.RunDAG(context.Background(), dag)
	if err != nil {
		log.Printf("[watchrunner] pipeline failed: %v", err)
		fmt.Printf("Pipeline error: %v\n", err)
		return
	}

	if len(result.FinalOutput) > 0 {
		fmt.Printf("Pipeline done: %d nodes, final: %d chars\n",
			len(result.NodeOutput), len(result.FinalOutput))
	} else {
		fmt.Printf("Pipeline finished, no final output. Errors: %v\n", result.Errors)
	}
}

// 鈹€鈹€鈹€ DAG Loader 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

type dagFile struct {
	Name  string     `yaml:"name"`
	Nodes []*dagNode `yaml:"nodes"`
	Edges []*dagEdge `yaml:"edges"`
}
type dagNode struct {
	ID        string               `yaml:"id"`
	Task      dagTask              `yaml:"task"`
	DependsOn []string             `yaml:"depends_on"`
	Worktree  types.WorktreePolicy `yaml:"worktree"`
}
type dagTask struct {
	ID    string       `yaml:"id"`
	Goal  string       `yaml:"goal"`
	Input string       `yaml:"input"`
	Agent dagAgentSpec `yaml:"agent"`
}
type dagAgentSpec struct {
	Name         string   `yaml:"name"`
	Role         string   `yaml:"role"`
	SystemPrompt string   `yaml:"system_prompt"`
	Tools        []string `yaml:"tools"`
	MaxRetries   int      `yaml:"max_retries"`
	Model        string   `yaml:"model"`
}
type dagEdge struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

// LoadDAGFromYAML loads a DAG from a pipeline YAML file.
func LoadDAGFromYAML(path string) (*types.DAG, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	var df dagFile
	if err := yaml.Unmarshal(data, &df); err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	dag := &types.DAG{
		Name:  df.Name,
		Nodes: make([]*types.Node, 0, len(df.Nodes)),
		Edges: make([]*types.Edge, 0, len(df.Edges)),
	}

	for _, n := range df.Nodes {
		node := &types.Node{
			ID:        n.ID,
			DependsOn: n.DependsOn,
			Worktree:  n.Worktree,
			Task: types.Task{
				ID:    n.Task.ID,
				Goal:  n.Task.Goal,
				Input: n.Task.Input,
				Agent: types.AgentSpec{
					Name:         n.Task.Agent.Name,
					Role:         n.Task.Agent.Role,
					SystemPrompt: n.Task.Agent.SystemPrompt,
					Tools:        n.Task.Agent.Tools,
					MaxRetries:   n.Task.Agent.MaxRetries,
					Model:        n.Task.Agent.Model,
				},
			},
		}
		dag.Nodes = append(dag.Nodes, node)
	}

	for _, e := range df.Edges {
		dag.Edges = append(dag.Edges, &types.Edge{From: e.From, To: e.To})
	}

	return dag, nil
}
