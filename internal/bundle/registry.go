package bundle

// The skill registry names the skills the canonical tree carries and the
// files a bundle must provide for them.

// coreSkillDirs are the skills the workflow depends on. They are the default
// install set.
var coreSkillDirs = []string{
	"spec-driven-planner",
	"spec-driven-brief-planner",
	"spec-driven-requirements-writer",
	"spec-driven-technical-designer",
	"spec-driven-task-decomposer",
	"spec-driven-task-implementer",
	"spec-driven-shared-protocol",
	"agent-work-auditor",
	"project-guidelines-writer",
}

// optionalSkillDirs are demoted skills kept for compatibility and explicit
// opt-in. The core workflow does not depend on them.
var optionalSkillDirs = []string{
	"long-running-work-planning",
	"code-review-hardening",
	"quality-grading",
	"universal-live-check",
}

// steroidSkillDirs are the thirteen skill directories the canonical tree
// carries. RequiredSkills keeps returning all of them for one compatibility
// release; CoreSkills is the default install set and OptionalSkills is the
// demoted set.
var steroidSkillDirs = []string{
	"spec-driven-planner",
	"spec-driven-technical-designer",
	"spec-driven-task-implementer",
	"spec-driven-requirements-writer",
	"spec-driven-task-decomposer",
	"spec-driven-brief-planner",
	"spec-driven-shared-protocol",
	"long-running-work-planning",
	"project-guidelines-writer",
	"agent-work-auditor",
	"code-review-hardening",
	"quality-grading",
	"universal-live-check",
}

// plannerSkill is the skill that carries normative references beside its
// entry point.
const plannerSkill = "spec-driven-planner"

// RequiredSkills returns the thirteen skill directory names. It remains the
// full set for one compatibility release; new installs use CoreSkills.
func RequiredSkills() []string {
	skills := make([]string, len(steroidSkillDirs))
	copy(skills, steroidSkillDirs)
	return skills
}

// RequiredSkillFiles returns the required skill file paths for the given
// skills.
//
// Every skill contributes its entry point. The planner contributes its two
// normative references as well, because the workflow depends on them.
func RequiredSkillFiles(skills []string) []string {
	files := make([]string, 0, len(skills)+2)
	for _, skill := range skills {
		files = append(files, "universal/skills/"+skill+"/SKILL.md")
	}
	for _, skill := range skills {
		if skill == plannerSkill {
			files = append(files,
				"universal/skills/"+plannerSkill+"/references/lane-selection.md",
				"universal/skills/"+plannerSkill+"/references/full-lane-phases.md",
			)
			break
		}
	}
	return files
}

// CoreSkills returns the default install set.
func CoreSkills() []string {
	skills := make([]string, len(coreSkillDirs))
	copy(skills, coreSkillDirs)
	return skills
}

// OptionalSkills returns the demoted skills that require explicit opt-in.
func OptionalSkills() []string {
	skills := make([]string, len(optionalSkillDirs))
	copy(skills, optionalSkillDirs)
	return skills
}

// AllSkills returns the core and optional skills together.
func AllSkills() []string {
	return append(CoreSkills(), OptionalSkills()...)
}
