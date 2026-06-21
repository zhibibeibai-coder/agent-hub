// Package coordinator implements the brain: goal decomposition into DAGs.
package coordinator

import (
	"context"
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// DefaultCoordinator decomposes goals using an LLM-powered planner.
type DefaultCoordinator struct {
	roster    []types.AgentSpec
	rosterErr error
	client    *llm.Client
}

// New creates a coordinator with a registered agent roster.
func New(client *llm.Client) *DefaultCoordinator {
	roster := defaultRoster()
	rosterErr := ValidateRoster(roster)
	if rosterErr != nil {
		roster = nil
	}
	return &DefaultCoordinator{
		client:    client,
		roster:    cloneRoster(roster),
		rosterErr: rosterErr,
	}
}

func (c *DefaultCoordinator) Roster() []types.AgentSpec {
	return cloneRoster(c.roster)
}

func (c *DefaultCoordinator) RosterError() error {
	if c == nil {
		return fmt.Errorf("coordinator is nil")
	}
	return c.rosterErr
}

// Decompose takes a user goal and produces a parallel research DAG.
func (c *DefaultCoordinator) Decompose(ctx context.Context, goal string) (*types.DAG, error) {
	subTopics, err := c.extractSubTopics(ctx, goal)
	if err != nil {
		return nil, fmt.Errorf("decompose: %w", err)
	}

	dag := &types.DAG{
		Name:  goal,
		Nodes: make([]*types.Node, 0),
		Edges: make([]*types.Edge, 0),
	}

	researcher := c.findAgent("researcher")
	synthesizer := c.findAgent("synthesizer")

	for i, topic := range subTopics {
		nodeID := fmt.Sprintf("research_%d", i)
		node := &types.Node{
			ID: nodeID,
			Task: types.Task{
				ID:    nodeID,
				Goal:  fmt.Sprintf("Research sub-topic: %s", topic),
				Input: fmt.Sprintf("Thoroughly research the following sub-topic related to '%s':\n\n%s\n\nProvide key findings, important facts, and relevant analysis. Include specific data points and citations where possible.", goal, topic),
				Agent: researcher,
			},
		}
		dag.Nodes = append(dag.Nodes, node)
	}

	synthNode := &types.Node{
		ID: "synthesize",
		Task: types.Task{
			ID:    "synthesize",
			Goal:  "Synthesize research into a final report",
			Input: "",
			Agent: synthesizer,
		},
	}
	for i := range subTopics {
		synthNode.DependsOn = append(synthNode.DependsOn, fmt.Sprintf("research_%d", i))
	}
	dag.Nodes = append(dag.Nodes, synthNode)

	for i := range subTopics {
		dag.Edges = append(dag.Edges, &types.Edge{
			From: fmt.Sprintf("research_%d", i),
			To:   "synthesize",
		})
	}

	return dag, nil
}

// findAgent looks up an agent spec by role name.
func (c *DefaultCoordinator) findAgent(role string) types.AgentSpec {
	role = strings.ToLower(strings.TrimSpace(role))
	for _, a := range c.roster {
		if strings.ToLower(a.Role) == role {
			return a
		}
	}
	return types.AgentSpec{
		Name:         role,
		Role:         role,
		SystemPrompt: fmt.Sprintf("You are a %s. Complete the assigned task thoroughly.", role),
	}
}

var _ orchestrator.Coordinator = (*DefaultCoordinator)(nil)
