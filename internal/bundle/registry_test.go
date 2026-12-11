package bundle

import (
	"strings"
	"testing"
)

func TestRequiredSkills(t *testing.T) {
	skills := RequiredSkills()

	if len(skills) != 8 {
		t.Fatalf("skills = %d, want 8", len(skills))
	}
	if skills[0] != "sds-planner" {
		t.Fatalf("first skill = %q, want sds-planner", skills[0])
	}
	if skills[len(skills)-1] != "sds-guidelines-writer" {
		t.Fatalf("last skill = %q, want sds-guidelines-writer", skills[len(skills)-1])
	}
	for _, skill := range skills {
		if !strings.HasPrefix(skill, "sds-") {
			t.Errorf("skill %q does not carry the sds- prefix", skill)
		}
	}

	skills[0] = "mutated"
	if RequiredSkills()[0] != "sds-planner" {
		t.Fatal("the returned list is shared, want a copy")
	}
}

func TestRequiredSkillFiles(t *testing.T) {
	files := RequiredSkillFiles([]string{"sds-planner", "sds-reviewer"})
	joined := strings.Join(files, "\n")

	expected := []string{
		"universal/skills/sds-planner/SKILL.md",
		"universal/skills/sds-planner/references/lane-selection.md",
		"universal/skills/sds-planner/references/full-lane-phases.md",
		"universal/skills/sds-planner/references/shared-protocol.md",
		"universal/skills/sds-planner/references/document-templates.md",
		"universal/skills/sds-planner/references/subagent-contracts.md",
		"universal/skills/sds-reviewer/SKILL.md",
		"universal/skills/sds-reviewer/references/code-review.md",
	}
	for _, file := range expected {
		if !strings.Contains(joined, file) {
			t.Errorf("files are missing %q:\n%s", file, joined)
		}
	}
	if strings.Contains(joined, "sds-task-implementer") {
		t.Errorf("files include a skill that was not requested:\n%s", joined)
	}
}

func TestRequiredSkillFilesWithoutSkills(t *testing.T) {
	if files := RequiredSkillFiles(nil); len(files) != 0 {
		t.Fatalf("files = %v, want none", files)
	}
}

func TestCoreAndOptionalSkills(t *testing.T) {
	if got := len(CoreSkills()); got != 8 {
		t.Fatalf("core skills = %d, want 8", got)
	}
	if got := len(OptionalSkills()); got != 0 {
		t.Fatalf("optional skills = %d, want 0", got)
	}
	if got := len(AllSkills()); got != 8 {
		t.Fatalf("all skills = %d, want 8", got)
	}
}
