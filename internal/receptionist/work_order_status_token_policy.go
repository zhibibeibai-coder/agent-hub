package receptionist

type WorkOrderTokenPolicy struct {
	Decisions              int    `json:"decisions"`
	ModelOverrides         int    `json:"model_overrides"`
	CheckpointPreferences  int    `json:"checkpoint_preferences"`
	SemanticReviewRetries  int    `json:"semantic_review_retries"`
	ReplacementSuggestions int    `json:"replacement_suggestions"`
	UserFeedbackEvidence   int    `json:"user_feedback_evidence"`
	DetailsRedacted        bool   `json:"details_redacted"`
	Scope                  string `json:"scope"`
}

func cloneWorkOrderTokenPolicy(policy *WorkOrderTokenPolicy) *WorkOrderTokenPolicy {
	if policy == nil {
		return nil
	}
	cloned := *policy
	return &cloned
}
