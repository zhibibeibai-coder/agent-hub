package worker

import (
	"log"

	"github.com/zhibibeibai-coder/agent-hub/internal/artifact"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func attachDiscoveredArtifacts(res types.Result, launch LaunchContract) types.Result {
	paths, refs := artifact.NormalizeLegacyAndRefs(res.Artifacts, res.ArtifactRefs, launch.ArtifactNamespace)
	discovered := discoverArtifactRefs(launch)
	if len(discovered) == 0 && len(refs) == 0 {
		return res
	}
	if refs == nil {
		refs = make(map[string]types.ArtifactRef, len(discovered))
	}
	for key, ref := range discovered {
		if _, exists := refs[key]; !exists {
			refs[key] = ref
		}
	}
	res.ArtifactRefs = refs
	if len(discovered) > 0 {
		paths = artifact.LegacyPaths(refs)
	}
	res.Artifacts = paths
	return res
}

func discoverArtifactRefs(launch LaunchContract) map[string]types.ArtifactRef {
	store := launch.ArtifactStore
	if store == nil {
		store = artifact.NewLocalStoreBackend()
	}
	refs, err := store.Discover(launch.ArtifactDir, launch.ArtifactNamespace)
	if err != nil {
		log.Printf("[worker] artifact discovery failed for %s: %v", launch.ArtifactDir, err)
		return nil
	}
	return refs
}

func discoverArtifacts(root string) map[string]string {
	refs, err := artifact.NewLocalStoreBackend().Discover(root, "")
	if err != nil {
		log.Printf("[worker] legacy artifact discovery failed for %s: %v", root, err)
		return nil
	}
	return artifact.LegacyPaths(refs)
}
