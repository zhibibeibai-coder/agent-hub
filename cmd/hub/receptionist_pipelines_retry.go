package main

func countPipelineRetryPolicies(doc pipelineCatalogYAML) (int, int) {
	count, budget := 0, 0
	for _, node := range doc.Nodes {
		retries := node.Task.Agent.MaxRetries
		if retries <= 0 {
			continue
		}
		count++
		budget += retries
	}
	for _, stage := range doc.Stages {
		if stage.MaxRetries <= 0 {
			continue
		}
		count++
		budget += stage.MaxRetries
	}
	return count, budget
}
