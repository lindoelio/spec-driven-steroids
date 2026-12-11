package bundle

import (
	"io/fs"
	"strings"

	"github.com/lindoelio/spec-driven-steroids/internal/assets"
)

// The skill registry names the skills the canonical tree carries and the
// files a bundle must provide for them.

// coreSkillDirs are the skills the workflow depends on. They are the default
// install set and the only shipped set.
var coreSkillDirs = []string{
	"sds-planner",
	"sds-brief-planner",
	"sds-requirements-writer",
	"sds-technical-designer",
	"sds-task-decomposer",
	"sds-task-implementer",
	"sds-reviewer",
	"sds-guidelines-writer",
}

// RequiredSkills returns the shipped skill directory names.
func RequiredSkills() []string {
	skills := make([]string, len(coreSkillDirs))
	copy(skills, coreSkillDirs)
	return skills
}

// RequiredSkillFiles returns every file the given skills must provide.
//
// A skill contributes its entry point and every reference beside it, because
// the workflow depends on those references and a remote bundle that omits one
// must not be treated as complete.
func RequiredSkillFiles(skills []string) []string {
	if len(skills) == 0 {
		return nil
	}
	allowed := map[string]bool{}
	for _, skill := range skills {
		allowed[skill] = true
	}
	var files []string
	_ = fs.WalkDir(assets.CanonicalFS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative := strings.TrimPrefix(path, "./")
		parts := strings.SplitN(relative, "/", 3)
		if len(parts) != 3 || parts[0] != "skills" || !allowed[parts[1]] {
			return nil
		}
		files = append(files, "universal/"+relative)
		return nil
	})
	return files
}

// CoreSkills returns the default install set.
func CoreSkills() []string {
	return RequiredSkills()
}

// OptionalSkills returns the demoted skills. The inventory no longer carries
// any: every shipped skill is core.
func OptionalSkills() []string {
	return nil
}

// AllSkills returns every shipped skill.
func AllSkills() []string {
	return RequiredSkills()
}
