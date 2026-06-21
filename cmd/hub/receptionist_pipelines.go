package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

func (s *receptionistShell) renderPipelines() string {
	root := resolvePipelineCatalogRoot()
	entries, err := loadPipelineCatalog(root)
	if err != nil {
		return fmt.Sprintf("Pipeline catalog is not available: %v\n", err)
	}
	if len(entries) == 0 {
		return "No local pipeline templates found under pipelines/.\n"
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Local pipeline templates (%d)\n", len(entries)))
	for _, entry := range entries {
		b.WriteString(entry.render())
	}
	return b.String()
}

func resolvePipelineCatalogRoot() string {
	if root, ok := findUpwardDir("pipelines"); ok {
		return root
	}
	return "pipelines"
}

func findUpwardDir(name string) (string, bool) {
	wd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		candidate := filepath.Join(wd, name)
		if info, statErr := os.Stat(candidate); statErr == nil && info.IsDir() {
			return candidate, true
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			return "", false
		}
		wd = parent
	}
}

type pipelineCatalogEntry struct {
	Path            string
	Name            string
	Kind            string
	NodeCount       int
	EdgeCount       int
	StageCount      int
	RootCount       int
	MergeCount      int
	WorktreeCount   int
	AutoMergeCount  int
	VerificationCnt int
	RetryPolicyCnt  int
	RetryBudget     int
	Roles           []string
	Gates           []string
}

func loadPipelineCatalog(root string) ([]pipelineCatalogEntry, error) {
	var entries []pipelineCatalogEntry
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !isYAMLPath(path) {
			return nil
		}
		catalogEntry, parseErr := parsePipelineCatalogFile(root, path)
		if parseErr != nil {
			catalogEntry = pipelineCatalogEntry{Path: displayPipelinePath(root, path), Name: filepath.Base(path), Kind: "unreadable"}
		}
		entries = append(entries, catalogEntry)
		return nil
	})
	if os.IsNotExist(err) {
		return nil, nil
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, err
}

func parsePipelineCatalogFile(root, path string) (pipelineCatalogEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return pipelineCatalogEntry{}, err
	}
	var doc pipelineCatalogYAML
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return pipelineCatalogEntry{}, err
	}
	entry := pipelineCatalogEntry{
		Path:  displayPipelinePath(root, path),
		Name:  blankAs(doc.Name, filepath.Base(path)),
		Roles: sortedStrings(collectPipelineRoles(doc)),
		Gates: sortedStrings(collectPipelineGates(doc)),
	}
	entry.RetryPolicyCnt, entry.RetryBudget = countPipelineRetryPolicies(doc)
	if len(doc.Nodes) > 0 {
		entry.Kind = "dag"
		entry.NodeCount = len(doc.Nodes)
		entry.EdgeCount = len(doc.Edges)
		entry.RootCount, entry.MergeCount = countDAGFanShape(doc.Nodes)
		entry.WorktreeCount, entry.AutoMergeCount, entry.VerificationCnt = countWorktreePolicies(doc.Nodes)
		return entry, nil
	}
	entry.Kind = "stage_pipeline"
	entry.StageCount = len(doc.Stages)
	return entry, nil
}

func displayPipelinePath(root, path string) string {
	rel, err := filepath.Rel(filepath.Dir(root), path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func (e pipelineCatalogEntry) render() string {
	parts := []string{
		"path=" + e.Path,
		"name=" + compactPipelineField(e.Name),
		"kind=" + e.Kind,
	}
	switch e.Kind {
	case "dag":
		parts = append(parts,
			fmt.Sprintf("nodes=%d", e.NodeCount),
			fmt.Sprintf("edges=%d", e.EdgeCount),
			fmt.Sprintf("parallel_roots=%d", e.RootCount),
			fmt.Sprintf("merge_nodes=%d", e.MergeCount),
			fmt.Sprintf("worktree_nodes=%d", e.WorktreeCount),
			fmt.Sprintf("auto_merge_nodes=%d", e.AutoMergeCount),
			fmt.Sprintf("verification_commands=%d", e.VerificationCnt),
			fmt.Sprintf("retry_policy_entries=%d", e.RetryPolicyCnt),
			fmt.Sprintf("retry_budget=%d", e.RetryBudget),
		)
	default:
		parts = append(parts,
			fmt.Sprintf("stages=%d", e.StageCount),
			"gates="+joinedOrNone(e.Gates),
			fmt.Sprintf("retry_policy_entries=%d", e.RetryPolicyCnt),
			fmt.Sprintf("retry_budget=%d", e.RetryBudget),
		)
	}
	parts = append(parts, "roles="+joinedOrNone(e.Roles))
	return strings.Join(parts, " | ") + "\n"
}

type pipelineCatalogYAML struct {
	Name   string                 `yaml:"name"`
	Nodes  []pipelineCatalogNode  `yaml:"nodes"`
	Edges  []pipelineCatalogEdge  `yaml:"edges"`
	Stages []pipelineCatalogStage `yaml:"stages"`
}

type pipelineCatalogNode struct {
	ID        string                  `yaml:"id"`
	DependsOn []string                `yaml:"depends_on"`
	Task      pipelineCatalogTask     `yaml:"task"`
	Worktree  pipelineCatalogWorktree `yaml:"worktree"`
}

type pipelineCatalogTask struct {
	Agent pipelineCatalogAgent `yaml:"agent"`
}

type pipelineCatalogAgent struct {
	Role       string `yaml:"role"`
	MaxRetries int    `yaml:"max_retries"`
}

type pipelineCatalogWorktree struct {
	Enabled              bool     `yaml:"enabled"`
	AutoMerge            bool     `yaml:"auto_merge"`
	VerificationCommands []string `yaml:"verification_commands"`
}

type pipelineCatalogEdge struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

type pipelineCatalogStage struct {
	Name       string              `yaml:"name"`
	AgentRole  string              `yaml:"agent_role"`
	MaxRetries int                 `yaml:"max_retries"`
	Gate       pipelineCatalogGate `yaml:"gate"`
}

type pipelineCatalogGate struct {
	Type string `yaml:"type"`
}

func collectPipelineRoles(doc pipelineCatalogYAML) []string {
	var roles []string
	for _, node := range doc.Nodes {
		if role := strings.TrimSpace(node.Task.Agent.Role); role != "" {
			roles = append(roles, role)
		}
	}
	for _, stage := range doc.Stages {
		if role := strings.TrimSpace(stage.AgentRole); role != "" {
			roles = append(roles, role)
		}
	}
	return roles
}

func collectPipelineGates(doc pipelineCatalogYAML) []string {
	var gates []string
	for _, stage := range doc.Stages {
		if gate := strings.TrimSpace(stage.Gate.Type); gate != "" {
			gates = append(gates, gate)
		}
	}
	return gates
}

func countDAGFanShape(nodes []pipelineCatalogNode) (int, int) {
	roots, merges := 0, 0
	for _, node := range nodes {
		if len(node.DependsOn) == 0 {
			roots++
		}
		if len(node.DependsOn) > 1 {
			merges++
		}
	}
	return roots, merges
}

func countWorktreePolicies(nodes []pipelineCatalogNode) (int, int, int) {
	worktrees, autoMerges, commands := 0, 0, 0
	for _, node := range nodes {
		if !node.Worktree.Enabled {
			continue
		}
		worktrees++
		if node.Worktree.AutoMerge {
			autoMerges++
		}
		for _, command := range node.Worktree.VerificationCommands {
			if strings.TrimSpace(command) != "" {
				commands++
			}
		}
	}
	return worktrees, autoMerges, commands
}

func sortedStrings(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func isYAMLPath(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".yaml" || ext == ".yml"
}

func compactPipelineField(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, "|", "/")
	if len(value) > 96 {
		return value[:96] + "..."
	}
	return value
}
