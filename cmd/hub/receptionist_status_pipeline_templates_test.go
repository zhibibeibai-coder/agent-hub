package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistStatusFileIncludesPipelineTemplateSummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))

	statusPath := filepath.Join(t.TempDir(), "status.json")
	writeWorkOrderStatusFileWithHub(nil, store, nil, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	templates := status.PipelineTemplates
	if templates == nil || templates.Templates != 3 ||
		templates.DAGTemplates != 2 ||
		templates.StagePipelines != 1 ||
		templates.Unreadable != 0 ||
		!templates.DetailsRedacted ||
		templates.Scope != "local_pipeline_catalog" {
		t.Fatalf("unexpected pipeline template status: %#v\n%s", templates, data)
	}
	summaryJSON, err := json.Marshal(templates)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		"pipelines/dags/three-way-research.yaml",
		"software-watch-feature",
		"science-paper",
		"researcher",
		"synthesizer",
		"auto_review",
		"verification_commands",
		"production workflow orchestration proven",
	} {
		if strings.Contains(string(summaryJSON), forbidden) {
			t.Fatalf("pipeline template summary leaked detail %q:\n%s", forbidden, summaryJSON)
		}
	}
}
