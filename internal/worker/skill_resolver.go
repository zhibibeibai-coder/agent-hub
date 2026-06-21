package worker

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

const defaultSkillInstructionLimit = 2400

// LocalSkillResolver materializes role-declared skills into read-only harness context.
// It never executes skill scripts; it only reads SKILL.md metadata/instructions.
type LocalSkillResolver struct {
	Roots    []string
	MaxChars int

	mu    sync.RWMutex
	cache map[string]harness.SkillContext
}

func NewDefaultSkillResolver() *LocalSkillResolver {
	return &LocalSkillResolver{
		Roots:    defaultSkillRoots(),
		MaxChars: defaultSkillInstructionLimit,
		cache:    make(map[string]harness.SkillContext),
	}
}

func NewLocalSkillResolver(roots []string) *LocalSkillResolver {
	return &LocalSkillResolver{
		Roots:    dedupePaths(roots),
		MaxChars: defaultSkillInstructionLimit,
		cache:    make(map[string]harness.SkillContext),
	}
}

func (r *LocalSkillResolver) ResolveSkills(bindings []types.SkillBinding) []harness.SkillContext {
	if len(bindings) == 0 {
		return nil
	}
	out := make([]harness.SkillContext, 0, len(bindings))
	seen := make(map[string]bool)
	for _, binding := range bindings {
		name := strings.TrimSpace(binding.Name)
		if name == "" || !binding.Enabled || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, r.resolve(name))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (r *LocalSkillResolver) resolve(name string) harness.SkillContext {
	if r == nil {
		return harness.SkillContext{Name: name, Available: false, Error: "skill resolver unavailable"}
	}
	r.mu.RLock()
	if cached, ok := r.cache[name]; ok {
		r.mu.RUnlock()
		return cached
	}
	r.mu.RUnlock()

	ctx := r.load(name)

	r.mu.Lock()
	if r.cache == nil {
		r.cache = make(map[string]harness.SkillContext)
	}
	r.cache[name] = ctx
	r.mu.Unlock()
	return ctx
}

func (r *LocalSkillResolver) load(name string) harness.SkillContext {
	path := findSkillFile(r.Roots, name)
	if path == "" {
		return harness.SkillContext{Name: name, Available: false, Error: "SKILL.md not found"}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return harness.SkillContext{Name: name, Source: path, Available: false, Error: err.Error()}
	}
	desc, body := parseSkillDoc(string(data))
	body = limitString(strings.TrimSpace(body), r.limit())
	return harness.SkillContext{
		Name:         name,
		Description:  desc,
		Instructions: body,
		Source:       path,
		Available:    true,
	}
}

func (r *LocalSkillResolver) limit() int {
	if r == nil || r.MaxChars <= 0 {
		return defaultSkillInstructionLimit
	}
	return r.MaxChars
}

func findSkillFile(roots []string, name string) string {
	for _, root := range roots {
		if root == "" {
			continue
		}
		candidates := []string{
			filepath.Join(root, name, "SKILL.md"),
			filepath.Join(root, ".system", name, "SKILL.md"),
		}
		for _, candidate := range candidates {
			if fileExists(candidate) {
				return candidate
			}
		}
	}

	for _, root := range roots {
		var found string
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil || found != "" {
				return nil
			}
			if !entry.IsDir() || entry.Name() != name {
				return nil
			}
			candidate := filepath.Join(path, "SKILL.md")
			if fileExists(candidate) {
				found = candidate
				return filepath.SkipDir
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

func parseSkillDoc(raw string) (string, string) {
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return "", text
	}
	rest := strings.TrimPrefix(text, "---\n")
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return "", text
	}
	frontMatter := rest[:idx]
	body := strings.TrimPrefix(rest[idx:], "\n---")
	body = strings.TrimPrefix(body, "\n")
	return parseDescription(frontMatter), body
}

func parseDescription(frontMatter string) string {
	for _, line := range strings.Split(frontMatter, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "description" {
			continue
		}
		return strings.Trim(strings.TrimSpace(value), `"'`)
	}
	return ""
}

func defaultSkillRoots() []string {
	var roots []string
	if raw := os.Getenv("AGENT_HUB_SKILL_DIRS"); raw != "" {
		roots = append(roots, strings.Split(raw, string(os.PathListSeparator))...)
	}
	if codexHome := os.Getenv("CODEX_HOME"); codexHome != "" {
		roots = append(roots, filepath.Join(codexHome, "skills"))
	}
	if cwd, err := os.Getwd(); err == nil {
		roots = append(roots,
			filepath.Join(cwd, "skills"),
			filepath.Join(filepath.Dir(cwd), ".agents", "skills"),
			filepath.Join(filepath.Dir(cwd), ".codex", "skills"),
		)
	}
	if userProfile := os.Getenv("USERPROFILE"); userProfile != "" {
		roots = append(roots, filepath.Join(userProfile, ".codex", "skills"))
	}
	if home := os.Getenv("HOME"); home != "" {
		roots = append(roots, filepath.Join(home, ".codex", "skills"))
	}
	return dedupePaths(roots)
}

func dedupePaths(paths []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		clean := filepath.Clean(path)
		key := strings.ToLower(clean)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, clean)
	}
	return out
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func limitString(value string, limit int) string {
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return value[:limit] + "\n...[truncated]"
}
