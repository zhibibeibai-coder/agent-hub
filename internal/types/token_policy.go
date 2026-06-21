package types

type TokenPolicyDecision struct {
	Applied               bool                  `json:"applied,omitempty"`
	ModelOverride         string                `json:"model_override,omitempty"`
	CheckpointPreference  string                `json:"checkpoint_preference,omitempty"`
	RetryPreference       string                `json:"retry_preference,omitempty"`
	ReplacementPreference string                `json:"replacement_preference,omitempty"`
	Reason                string                `json:"reason,omitempty"`
	Evidence              []TokenPolicyEvidence `json:"evidence,omitempty"`
}

type TokenPolicyEvidence struct {
	Kind           string `json:"kind"`
	Role           string `json:"role,omitempty"`
	NodeID         string `json:"node_id,omitempty"`
	Model          string `json:"model,omitempty"`
	Success        bool   `json:"success,omitempty"`
	Degraded       bool   `json:"degraded,omitempty"`
	Tokens         int    `json:"tokens,omitempty"`
	DurationMillis int64  `json:"duration_millis,omitempty"`
	Feedback       string `json:"feedback,omitempty"`
}

func (d TokenPolicyDecision) IsZero() bool {
	return !d.Applied &&
		d.ModelOverride == "" &&
		d.CheckpointPreference == "" &&
		d.RetryPreference == "" &&
		d.ReplacementPreference == "" &&
		d.Reason == "" &&
		len(d.Evidence) == 0
}
