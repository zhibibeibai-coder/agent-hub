package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesPipelineTemplatesObservation(t *testing.T) {
	templates := &WorkOrderPipelineTemplates{
		Templates:       3,
		DAGTemplates:    2,
		StagePipelines:  1,
		Unreadable:      1,
		DetailsRedacted: true,
		Scope:           "local_pipeline_catalog",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		PipelineTemplates: templates,
	})
	templates.Templates = 99
	templates.Scope = "production workflow orchestration proven"

	if status.PipelineTemplates == nil || status.PipelineTemplates.Templates != 3 ||
		status.PipelineTemplates.DAGTemplates != 2 ||
		status.PipelineTemplates.StagePipelines != 1 ||
		status.PipelineTemplates.Unreadable != 1 ||
		!status.PipelineTemplates.DetailsRedacted ||
		status.PipelineTemplates.Scope != "local_pipeline_catalog" {
		t.Fatalf("expected cloned pipeline template summary, got %#v", status.PipelineTemplates)
	}
}
