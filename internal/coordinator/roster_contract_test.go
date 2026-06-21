package coordinator

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestDefaultRosterSatisfiesCoordinatorContract(t *testing.T) {
	c := New(llm.NewClient(llm.Config{}))
	if err := c.RosterError(); err != nil {
		t.Fatalf("default roster should satisfy contract: %v", err)
	}
	if got := len(c.Roster()); got == 0 || got > MaxCoordinatorRosterAgents {
		t.Fatalf("default roster size should be within contract, got %d", got)
	}
}

func TestValidateRosterRejectsMoreThanTwentyAgents(t *testing.T) {
	roster := make([]types.AgentSpec, MaxCoordinatorRosterAgents+1)
	for i := range roster {
		roster[i] = validAgent("agent-" + string(rune('a'+i)))
	}

	err := ValidateRoster(roster)
	if err == nil || !strings.Contains(err.Error(), "max is 20") {
		t.Fatalf("expected max roster error, got %v", err)
	}
}

func TestValidateRosterRejectsDuplicateRoles(t *testing.T) {
	err := ValidateRoster([]types.AgentSpec{
		validAgent("coder"),
		validAgent("Coder"),
	})
	if err == nil || !strings.Contains(err.Error(), "duplicated") {
		t.Fatalf("expected duplicate role error, got %v", err)
	}
}

func TestValidateRosterRejectsIncompleteAgentBinding(t *testing.T) {
	agent := validAgent("coder")
	agent.Skills = []types.SkillBinding{{Enabled: true}}

	err := ValidateRoster([]types.AgentSpec{agent})
	if err == nil || !strings.Contains(err.Error(), "skill binding") {
		t.Fatalf("expected skill binding error, got %v", err)
	}
}

func TestCoordinatorRosterReturnsDefensiveCopy(t *testing.T) {
	c := New(llm.NewClient(llm.Config{}))
	roster := c.Roster()
	roster[0].Role = "mutated"
	roster[0].Tools[0] = "mutated_tool"

	fresh := c.Roster()
	if fresh[0].Role == "mutated" || fresh[0].Tools[0] == "mutated_tool" {
		t.Fatalf("roster should be a defensive copy, got %#v", fresh[0])
	}
}

func TestDefaultPaperReviewerUsesCredibilityFirstRubric(t *testing.T) {
	c := New(llm.NewClient(llm.Config{}))
	var prompt string
	for _, agent := range c.Roster() {
		if agent.Role == "paper_reviewer" {
			prompt = agent.SystemPrompt
			break
		}
	}
	if prompt == "" {
		t.Fatal("default roster missing paper_reviewer")
	}
	for _, want := range []string{
		"Source Coverage",
		"Contract Completeness",
		"Experiment Reproducibility",
		"Statistical Validity",
		"Evidence Alignment",
		"Failure Honesty",
		"Paper Structure",
		"OVERALL SCORE: X/35",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("paper reviewer prompt missing %q:\n%s", want, prompt)
		}
	}
	for _, old := range []string{"Novelty", "Technical Quality", "Clarity", "4. Completeness", "5. Reproducibility (1-5)", "X/25"} {
		if strings.Contains(prompt, old) {
			t.Fatalf("paper reviewer prompt should not contain old rubric %q:\n%s", old, prompt)
		}
	}
}

func validAgent(role string) types.AgentSpec {
	return types.AgentSpec{
		Name:         role + "-agent",
		Role:         role,
		SystemPrompt: "complete assigned work",
		Tools:        []string{"read_file"},
	}
}
