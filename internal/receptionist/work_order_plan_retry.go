package receptionist

func applyDefaultPlanRetries(nodes []WorkPlanNode, retries int) {
	if retries <= 0 {
		return
	}
	for i := range nodes {
		if nodes[i].MaxRetries <= 0 {
			nodes[i].MaxRetries = retries
		}
	}
}
