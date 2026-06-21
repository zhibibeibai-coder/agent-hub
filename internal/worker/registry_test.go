package worker

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
)

func TestResolveHarness_CoversDefaultCoordinatorRoster(t *testing.T) {
	c := coordinator.New(llm.NewClient(llm.Config{}))
	for _, agent := range c.Roster() {
		if h := ResolveHarness(llm.NewClient(llm.Config{}), agent.Role); h == nil {
			t.Fatalf("default roster role %q must have a formal harness; no-harness execution must fail closed", agent.Role)
		}
	}
}

func TestResolveHarness_WriterUsesWritingHarness(t *testing.T) {
	h := ResolveHarness(llm.NewClient(llm.Config{}), "writer")
	if h == nil {
		t.Fatalf("writer should resolve to a formal harness")
	}
	if h.Name() != "writing" {
		t.Fatalf("expected writer to use writing harness, got %q", h.Name())
	}
}

func TestResolveHarness_ProductAndDocumenterUseScopedHarnesses(t *testing.T) {
	productHarness := ResolveHarness(llm.NewClient(llm.Config{}), "product")
	if productHarness == nil || productHarness.Name() != "research" {
		t.Fatalf("expected product to use research harness, got %#v", productHarness)
	}
	productCaps := CapabilitiesFor("product")
	if !productCaps.ReadFS || productCaps.WriteFS || productCaps.ExecuteCommands || productCaps.NetworkAccess {
		t.Fatalf("product should be read-only for repository planning, got %+v", productCaps)
	}

	documenterHarness := ResolveHarness(llm.NewClient(llm.Config{}), "documenter")
	if documenterHarness == nil || documenterHarness.Name() != "writing" {
		t.Fatalf("expected documenter to use writing harness, got %#v", documenterHarness)
	}
	documenterCaps := CapabilitiesFor("documenter")
	if !documenterCaps.ReadFS || !documenterCaps.WriteFS || documenterCaps.ExecuteCommands || documenterCaps.NetworkAccess {
		t.Fatalf("documenter should read/write docs without command/network access, got %+v", documenterCaps)
	}
}

func TestResolveHarness_TesterUsesTestHarnessWithCommandCapability(t *testing.T) {
	h := ResolveHarness(llm.NewClient(llm.Config{}), "tester")
	if h == nil {
		t.Fatalf("tester should resolve to a formal harness")
	}
	if h.Name() != "test" {
		t.Fatalf("expected tester to use test harness, got %q", h.Name())
	}
	caps := CapabilitiesFor("tester")
	if !caps.ExecuteCommands || !caps.ReadFS {
		t.Fatalf("tester should be able to execute commands and read results, got %+v", caps)
	}
	if caps.WriteFS || caps.WriteSourceRepo {
		t.Fatalf("tester should not receive write capabilities by default, got %+v", caps)
	}
}

func TestAllowedToolsFor_FiltersByCapabilities(t *testing.T) {
	tools := AllowedToolsFor(
		[]string{"read_file", "write_file", "git_diff"},
		t.TempDir(),
		CapabilitiesFor("reviewer"),
	)

	if len(tools) != 2 {
		t.Fatalf("expected 2 tools for reviewer, got %d", len(tools))
	}
	if tools[0].Name() != "git_diff" || tools[1].Name() != "read_file" {
		t.Fatalf("unexpected tool set/order: %s, %s", tools[0].Name(), tools[1].Name())
	}
}

func TestAllowedToolsFor_UnknownToolsDropped(t *testing.T) {
	tools := AllowedToolsFor(
		[]string{"read_file", "unknown_tool"},
		t.TempDir(),
		CapabilitiesFor("coder"),
	)

	if len(tools) != 1 || tools[0].Name() != "read_file" {
		t.Fatalf("expected only read_file, got %#v", tools)
	}
}

func TestAllowedToolsFor_CoderCannotGetDisallowedTool(t *testing.T) {
	tools := AllowedToolsFor(
		[]string{"read_file", "write_file", "git_diff"},
		t.TempDir(),
		CapabilitiesFor("coder"),
	)

	if len(tools) != 3 {
		t.Fatalf("expected coder to receive declared read/write/diff tools, got %d", len(tools))
	}
}

func TestRegistryBuildWorkersRejectsSandboxWhenSandboxDisabled(t *testing.T) {
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{
		WorkerCount:   1,
		BackendPolicy: "goroutine_only",
		NoSandbox:     true,
		SandboxAPIURL: "http://sandbox",
		SandboxTplID:  "tpl",
	})

	_, err := registry.BuildWorkers([]config.WorkerSettings{{Name: "sandbox-a", Type: "sandbox"}})
	if err == nil || !strings.Contains(err.Error(), "sandbox is disabled") {
		t.Fatalf("expected sandbox-disabled roster rejection, got %v", err)
	}
}

func TestRegistryBuildWorkersRejectsGoroutineWhenSandboxRequired(t *testing.T) {
	registry := &Registry{
		cfg:            RegistryConfig{},
		client:         llm.NewClient(llm.Config{}),
		workerType:     "sandbox",
		requireSandbox: true,
	}

	_, err := registry.BuildWorkers([]config.WorkerSettings{{Name: "host-a", Type: "goroutine"}})
	if err == nil || !strings.Contains(err.Error(), "sandbox is required") {
		t.Fatalf("expected sandbox-required roster rejection, got %v", err)
	}
}
