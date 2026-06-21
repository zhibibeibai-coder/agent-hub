package main

import "fmt"

func (s *receptionistShell) handleObservabilityBuiltIn(lower string) bool {
	switch lower {
	case "/swarm":
		fmt.Print(s.renderSwarm())
	case "/tasks":
		fmt.Print(s.renderTaskHall())
	case "/agents":
		fmt.Print(s.renderAgentRoster())
	case "/skills":
		fmt.Print(s.renderSkills())
	case "/environments":
		fmt.Print(s.renderEnvironments())
	case "/vaults":
		fmt.Print(s.renderVaults())
	case "/pipelines":
		fmt.Print(s.renderPipelines())
	case "/memory-stores":
		fmt.Print(s.renderMemoryStores())
	default:
		return false
	}
	return true
}
