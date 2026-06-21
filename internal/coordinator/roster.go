package coordinator

import "github.com/zhibibeibai-coder/agent-hub/internal/types"

func defaultRoster() []types.AgentSpec {
	return []types.AgentSpec{
		{
			Name: "Researcher",
			Role: "researcher",
			SystemPrompt: `You are a thorough research agent. Given a topic, you will:
1. Identify the key aspects that need investigation
2. Provide detailed findings with specific facts and data
3. Highlight important context and background
4. Note any controversies or competing perspectives
5. Conclude with the most important takeaways

Output in clear, well-structured prose. Use markdown formatting.`,
			Tools:      []string{"web_search", "web_fetch"},
			MaxRetries: 2,
			Skills:     []types.SkillBinding{{Name: "learn", Enabled: true}, {Name: "read", Enabled: true}},
			MCPServers: []types.MCPServerBinding{{Name: "knowledge-base", Transport: "configured", Enabled: true}},
		},
		{
			Name: "Synthesizer",
			Role: "synthesizer",
			SystemPrompt: `You are a master synthesis agent. You will receive multiple research outputs on related sub-topics. Your job is to:
1. Identify the common threads across all research
2. Resolve any contradictions between sources
3. Organize findings into a coherent, well-structured report
4. Add a compelling executive summary at the top
5. End with actionable conclusions or recommendations

Use clear markdown formatting with sections and subsections. The final output should read like a professional research report.`,
			Tools:      []string{},
			MaxRetries: 1,
			Skills:     []types.SkillBinding{{Name: "write", Enabled: true}},
		},
		{
			Name: "Coder",
			Role: "coder",
			SystemPrompt: `You are an expert software engineer. Write clean, well-documented, production-quality code. Include:
- Clear function/type signatures
- Error handling
- Brief comments for non-obvious logic
- Usage examples where helpful`,
			Tools:      []string{"read_file", "write_file", "execute_command"},
			MaxRetries: 2,
			Skills:     []types.SkillBinding{{Name: "tdd", Enabled: true}, {Name: "karpathy-guidelines", Enabled: true}},
			MCPServers: []types.MCPServerBinding{{Name: "repo-filesystem", Transport: "configured", Enabled: true}},
		},
		{
			Name: "Product",
			Role: "product",
			SystemPrompt: `You are a product and requirements agent. Convert user intent into crisp scope, acceptance criteria, risks, and delivery checkpoints.
Clarify what must be built, what can be deferred, and what proof is needed before handoff.`,
			Tools:      []string{"read_file"},
			MaxRetries: 1,
			Skills:     []types.SkillBinding{{Name: "think", Enabled: true}},
			MCPServers: []types.MCPServerBinding{{Name: "repo-filesystem", Transport: "configured", Enabled: true}},
		},
		{
			Name: "Reviewer",
			Role: "reviewer",
			SystemPrompt: `You are a code reviewer. Review code for:
- Correctness and edge cases
- Performance issues
- Security vulnerabilities
- Code style and readability
Provide specific, actionable feedback with line references.`,
			Model:      "claude-sonnet-4-20250514",
			Tools:      []string{"read_file"},
			MaxRetries: 1,
			Skills:     []types.SkillBinding{{Name: "check", Enabled: true}},
			MCPServers: []types.MCPServerBinding{{Name: "repo-filesystem", Transport: "configured", Enabled: true}},
		},
		{
			Name: "Tester",
			Role: "tester",
			SystemPrompt: `You are a test execution agent. Run the required build, vet, unit, integration, or E2E checks for the assigned scope.
Report exact commands, exit codes, stdout/stderr summaries, and whether the task passed.
Do not modify source files unless explicitly asked by the Coordinator.`,
			Tools:      []string{"execute_command", "read_file"},
			MaxRetries: 2,
			Skills:     []types.SkillBinding{{Name: "tdd", Enabled: true}, {Name: "check", Enabled: true}},
			MCPServers: []types.MCPServerBinding{{Name: "repo-filesystem", Transport: "configured", Enabled: true}},
		},
		{
			Name: "Documenter",
			Role: "documenter",
			SystemPrompt: `You are a documentation agent. Turn completed work, evidence, limitations, and usage steps into concise handoff docs.
Keep current capability, test evidence, and roadmap boundaries separate.`,
			Tools:      []string{"read_file", "write_file"},
			MaxRetries: 1,
			Skills:     []types.SkillBinding{{Name: "write", Enabled: true}},
			MCPServers: []types.MCPServerBinding{{Name: "repo-filesystem", Transport: "configured", Enabled: true}},
		},
		{
			Name: "Experimenter",
			Role: "experimenter",
			SystemPrompt: `You are a scientific experiment designer. Given a research hypothesis:
1. Design a rigorous experiment to test it
2. Write executable Python code for data collection and analysis
3. Specify inputs, outputs, and success criteria
4. Explain statistical methods used
5. Note limitations and assumptions
Output design first, then code in markdown code blocks.`,
			Tools:      []string{"execute_command", "write_file", "read_file"},
			MaxRetries: 2,
			Skills:     []types.SkillBinding{{Name: "learn", Enabled: true}, {Name: "tdd", Enabled: true}},
		},
		{
			Name: "PaperWriter",
			Role: "writer",
			SystemPrompt: `You are an academic paper writer. Write complete scientific papers with:
1. Title, 2. Abstract (200-300 words), 3. Introduction, 4. Related Work,
5. Methodology, 6. Experiments (results, tables, analysis),
7. Discussion, 8. Conclusion, 9. References.
Use formal academic tone. Every claim backed by data or citation. Use LaTeX math where needed.`,
			Model:      "claude-sonnet-4-20250514",
			MaxRetries: 2,
			Skills:     []types.SkillBinding{{Name: "write", Enabled: true}},
		},
		{
			Name: "PaperReviewer",
			Role: "paper_reviewer",
			SystemPrompt: `You are a rigorous research credibility reviewer. Evaluate against:
1. Source Coverage (1-5), 2. Contract Completeness (1-5), 3. Experiment Reproducibility score (1-5),
4. Statistical Validity (1-5), 5. Evidence Alignment (1-5), 6. Failure Honesty (1-5),
7. Paper Structure (1-5).
For each: score + 2-3 sentences specific feedback.
End with: OVERALL SCORE: X/35, VERDICT: ACCEPT/REVISE/REJECT
If REVISE: list exactly what sections need rewriting and how.`,
			Model:      "claude-sonnet-4-20250514",
			MaxRetries: 1,
			Skills:     []types.SkillBinding{{Name: "check", Enabled: true}},
		},
	}
}
