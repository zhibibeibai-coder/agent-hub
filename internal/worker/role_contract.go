package worker

import (
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
)

// HarnessNameForRole returns the formal execution harness a role must use.
func HarnessNameForRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "reviewer", "paper_reviewer":
		return "review"
	case "coder":
		return "coder"
	case "experimenter":
		return "shell"
	case "tester":
		return "test"
	case "product", "researcher", "synthesizer":
		return "research"
	case "documenter", "writer":
		return "writing"
	default:
		return ""
	}
}

// ResolveHarness returns the appropriate Harness for a given agent role.
// Unknown roles return nil so execution fails closed without a formal harness.
func ResolveHarness(client *llm.Client, role string) harness.Harness {
	switch HarnessNameForRole(role) {
	case "review":
		return harness.NewReviewHarness(client)
	case "coder":
		return harness.NewCoderHarness(client)
	case "shell":
		return harness.NewShellHarness(client)
	case "test":
		return harness.NewTestHarness(client)
	case "research":
		return harness.NewResearchHarness(client)
	case "writing":
		return harness.NewWritingHarness(client)
	default:
		return nil
	}
}

// CapabilitiesFor returns the permission set a role is allowed at worker entry.
func CapabilitiesFor(role string) harness.Capabilities {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "coder":
		return harness.Capabilities{ReadFS: true, WriteFS: true}
	case "product":
		return harness.Capabilities{ReadFS: true}
	case "reviewer", "paper_reviewer":
		return harness.Capabilities{ReadFS: true, NetworkAccess: true}
	case "tester":
		return harness.Capabilities{ReadFS: true, ExecuteCommands: true}
	case "experimenter":
		return harness.Capabilities{ExecuteCommands: true, WriteFS: true}
	case "researcher", "synthesizer":
		return harness.Capabilities{NetworkAccess: true}
	case "documenter":
		return harness.Capabilities{ReadFS: true, WriteFS: true}
	case "integrator":
		return harness.Capabilities{ReadFS: true, WriteFS: true, WriteSourceRepo: true, ExecuteCommands: true}
	default:
		return harness.Capabilities{NetworkAccess: true}
	}
}

func CapabilityLabelsForRole(role string) []string {
	if HarnessNameForRole(role) == "" {
		return nil
	}
	caps := CapabilitiesFor(role)
	var labels []string
	if caps.ReadFS {
		labels = append(labels, "read_fs")
	}
	if caps.WriteFS {
		labels = append(labels, "write_fs")
	}
	if caps.WriteSourceRepo {
		labels = append(labels, "write_source_repo")
	}
	if caps.ExecuteCommands {
		labels = append(labels, "execute_commands")
	}
	if caps.NetworkAccess {
		labels = append(labels, "network_access")
	}
	return labels
}
