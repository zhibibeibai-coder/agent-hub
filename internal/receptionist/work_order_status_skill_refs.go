package receptionist

type WorkOrderSkillRefs struct {
	DeclaredSkills      int    `json:"declared_skills"`
	AgentsWithSkills    int    `json:"agents_with_skills"`
	RequiredSkills      int    `json:"required_skills"`
	AvailableSkills     int    `json:"available_skills"`
	UnavailableSkills   int    `json:"unavailable_skills"`
	RequiredUnavailable int    `json:"required_unavailable"`
	SkillNamesRedacted  bool   `json:"skill_names_redacted"`
	SkillBodiesRedacted bool   `json:"skill_bodies_redacted"`
	Scope               string `json:"scope"`
}

func cloneWorkOrderSkillRefs(skillRefs *WorkOrderSkillRefs) *WorkOrderSkillRefs {
	if skillRefs == nil {
		return nil
	}
	cloned := *skillRefs
	return &cloned
}
