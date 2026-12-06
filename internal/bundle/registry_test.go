package bundle

import (
	"strings"
	"testing"
)

func TestRequiredSkills(t *testing.T) {
	skills := RequiredSkills()

	if len(skills) != 13 {
		t.Fatalf("skills = %d, want 13", len(skills))
	}
	if skills[0] != "spec-driven-planner" {
		t.Fatalf("first skill = %q, want spec-driven-planner", skills[0])
	}
	if skills[len(skills)-1] != "universal-live-check" {
		t.Fatalf("last skill = %q, want universal-live-check", skills[len(skills)-1])
	}

	skills[0] = "mutated"
	if RequiredSkills()[0] != "spec-driven-planner" {
		t.Fatal("the returned list is shared, want a copy")
	}
}

func TestRequiredSkillFiles(t *testing.T) {
	files := RequiredSkillFiles([]string{"spec-driven-planner", "quality-grading"})

	expected := []string{
		"universal/skills/spec-driven-planner/SKILL.md",
		"universal/skills/quality-grading/SKILL.md",
		"universal/skills/spec-driven-planner/references/lane-selection.md",
		"universal/skills/spec-driven-planner/references/full-lane-phases.md",
	}
	if len(files) != len(expected) {
		t.Fatalf("files = %v, want %v", files, expected)
	}
	for index, file := range expected {
		if files[index] != file {
			t.Fatalf("file %d = %q, want %q", index, files[index], file)
		}
	}
}

func TestRequiredSkillFilesWithoutThePlanner(t *testing.T) {
	files := RequiredSkillFiles([]string{"quality-grading"})

	if len(files) != 1 {
		t.Fatalf("files = %v, want one entry point", files)
	}
	if strings.Contains(strings.Join(files, " "), "references") {
		t.Fatalf("files = %v, want no planner references", files)
	}
}

func TestRequiredSkillFilesWithoutSkills(t *testing.T) {
	if files := RequiredSkillFiles(nil); len(files) != 0 {
		t.Fatalf("files = %v, want none", files)
	}
}

func TestCoreAndOptionalSkills(t *testing.T) {
	if got := len(CoreSkills()); got != 9 {
		t.Fatalf("core skills = %d, want 9", got)
	}
	if got := len(OptionalSkills()); got != 4 {
		t.Fatalf("optional skills = %d, want 4", got)
	}
	if got := len(AllSkills()); got != 13 {
		t.Fatalf("all skills = %d, want 13", got)
	}
	for _, skill := range CoreSkills() {
		if !contains(RequiredSkills(), skill) {
			t.Errorf("core skill %s is not in the required set", skill)
		}
	}
}
