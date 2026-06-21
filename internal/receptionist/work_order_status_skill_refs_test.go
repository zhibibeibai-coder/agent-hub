package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesSkillRefsObservation(t *testing.T) {
	skillRefs := &WorkOrderSkillRefs{
		DeclaredSkills:      3,
		AgentsWithSkills:    2,
		RequiredSkills:      1,
		AvailableSkills:     2,
		UnavailableSkills:   1,
		RequiredUnavailable: 1,
		SkillNamesRedacted:  true,
		SkillBodiesRedacted: true,
		Scope:               "local_skill_boundary",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		SkillRefs: skillRefs,
	})
	skillRefs.DeclaredSkills = 99
	skillRefs.Scope = "cloud Skills store completed"

	if status.SkillRefs == nil || status.SkillRefs.DeclaredSkills != 3 ||
		status.SkillRefs.AgentsWithSkills != 2 ||
		status.SkillRefs.RequiredSkills != 1 ||
		status.SkillRefs.AvailableSkills != 2 ||
		status.SkillRefs.UnavailableSkills != 1 ||
		status.SkillRefs.RequiredUnavailable != 1 ||
		!status.SkillRefs.SkillNamesRedacted ||
		!status.SkillRefs.SkillBodiesRedacted ||
		status.SkillRefs.Scope != "local_skill_boundary" {
		t.Fatalf("expected cloned skill refs summary, got %#v", status.SkillRefs)
	}
}
