package worker

import "github.com/zhibibeibai-coder/agent-hub/internal/types"

func cloneWorkerProcessTaskRecords(src []WorkerProcessTaskRecord) []WorkerProcessTaskRecord {
	if len(src) == 0 {
		return nil
	}
	dst := make([]WorkerProcessTaskRecord, 0, len(src))
	for _, record := range src {
		record.Spec = cloneExecutionSpec(record.Spec)
		record.Result = cloneResult(record.Result)
		record.ResultEnvelope.ArtifactRefs = cloneArtifactRefs(record.ResultEnvelope.ArtifactRefs)
		dst = append(dst, record)
	}
	return dst
}

func cloneExecutionSpec(src types.ExecutionSpec) types.ExecutionSpec {
	dst := src
	dst.MemoryIDs = append([]string(nil), src.MemoryIDs...)
	dst.Skills = cloneSkillBindings(src.Skills)
	dst.MCPServers = cloneMCPServerBindings(src.MCPServers)
	dst.AllowedToolNames = append([]string(nil), src.AllowedToolNames...)
	dst.Capabilities = cloneWorkerProcessAnyMap(src.Capabilities)
	dst.MergedContext = cloneWorkerProcessAnyMap(src.MergedContext)
	dst.Task.Context = cloneWorkerProcessAnyMap(src.Task.Context)
	dst.Task.Agent = cloneAgentSpec(src.Task.Agent)
	dst.Agent = cloneAgentSpec(src.Agent)
	dst.TokenPolicy.Evidence = append([]types.TokenPolicyEvidence(nil), src.TokenPolicy.Evidence...)
	return dst
}

func cloneAgentSpec(src types.AgentSpec) types.AgentSpec {
	dst := src
	dst.Tools = append([]string(nil), src.Tools...)
	dst.Skills = cloneSkillBindings(src.Skills)
	dst.MCPServers = cloneMCPServerBindings(src.MCPServers)
	return dst
}

func cloneResult(src types.Result) types.Result {
	dst := src
	dst.Artifacts = cloneWorkerProcessStringMap(src.Artifacts)
	dst.ArtifactRefs = cloneArtifactRefs(src.ArtifactRefs)
	dst.MemoryProposals = append([]types.MemoryProposal(nil), src.MemoryProposals...)
	dst.Worktree.VerificationCommands = append([]string(nil), src.Worktree.VerificationCommands...)
	dst.Worktree.Verification = append([]types.WorktreeCommandReport(nil), src.Worktree.Verification...)
	dst.TokenPolicy.Evidence = append([]types.TokenPolicyEvidence(nil), src.TokenPolicy.Evidence...)
	return dst
}

func cloneArtifactRefs(src map[string]types.ArtifactRef) map[string]types.ArtifactRef {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]types.ArtifactRef, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func cloneWorkerProcessStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func cloneWorkerProcessAnyMap(src map[string]any) map[string]any {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]any, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}
