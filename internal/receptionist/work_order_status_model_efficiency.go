package receptionist

type WorkOrderModelEfficiency struct {
	Profiles              int    `json:"profiles"`
	TokenTrackedModels    int    `json:"token_tracked_models"`
	LowestAvgTokens       int    `json:"lowest_avg_tokens"`
	SuccessTrackedModels  int    `json:"success_tracked_models"`
	HighestSuccessRatePct int    `json:"highest_success_rate_pct"`
	ModelNamesRedacted    bool   `json:"model_names_redacted"`
	Scope                 string `json:"scope"`
}

func cloneWorkOrderModelEfficiency(efficiency *WorkOrderModelEfficiency) *WorkOrderModelEfficiency {
	if efficiency == nil {
		return nil
	}
	cloned := *efficiency
	return &cloned
}
