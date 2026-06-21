package receptionist

type WorkOrderPipelineTemplates struct {
	Templates       int    `json:"templates"`
	DAGTemplates    int    `json:"dag_templates"`
	StagePipelines  int    `json:"stage_pipelines"`
	Unreadable      int    `json:"unreadable"`
	DetailsRedacted bool   `json:"details_redacted"`
	Scope           string `json:"scope"`
}

func cloneWorkOrderPipelineTemplates(templates *WorkOrderPipelineTemplates) *WorkOrderPipelineTemplates {
	if templates == nil {
		return nil
	}
	cloned := *templates
	return &cloned
}
