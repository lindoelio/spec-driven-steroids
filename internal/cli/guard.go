package cli

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lindoelio/spec-driven-steroids/internal/state"
)

var (
	guardFilesPattern    = regexp.MustCompile(`(?im)^\s*-\s+Files:\s+(.+)$`)
	guardBacktickPattern = regexp.MustCompile("`([^`]+)`")
)

// plannedFiles returns the files the approved plan says it will touch. The
// guard uses this list instead of every dirty path in the working tree.
func plannedFiles(root, slug string, value state.State) ([]string, error) {
	name := "tasks.md"
	if value.Lane == state.LaneBrief {
		name = "brief.md"
	} else if _, err := os.Stat(filepath.Join(root, ".specs", "changes", slug, name)); err != nil {
		if _, briefErr := os.Stat(filepath.Join(root, ".specs", "changes", slug, "brief.md")); briefErr == nil {
			name = "brief.md"
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, ".specs", "changes", slug, name))
	if err != nil {
		if os.IsNotExist(err) {
			// Grooming runs before any artifact exists; the guard then falls
			// back to every changed path outside the planning directories.
			return nil, nil
		}
		return nil, err
	}
	var files []string
	for _, match := range guardFilesPattern.FindAllStringSubmatch(string(raw), -1) {
		for _, pathMatch := range guardBacktickPattern.FindAllStringSubmatch(match[1], -1) {
			if value := normalizeGuardPath(pathMatch[1]); value != "" {
				files = append(files, value)
			}
		}
	}
	return files, nil
}

func guardChanges(root string, planned []string) ([]string, error) {
	changed, err := implementationChanges(root)
	if err != nil {
		return nil, err
	}
	if len(planned) == 0 {
		return changed, nil
	}
	filtered := make([]string, 0, len(changed))
	for _, changedPath := range changed {
		if matchesPlannedPath(changedPath, planned) {
			filtered = append(filtered, changedPath)
		}
	}
	return filtered, nil
}

func matchesPlannedPath(changed string, planned []string) bool {
	changed = normalizeGuardPath(changed)
	for _, candidate := range planned {
		if changed == candidate {
			return true
		}
		if strings.HasSuffix(candidate, "/") && strings.HasPrefix(changed, candidate) {
			return true
		}
		if strings.Contains(candidate, "**") {
			prefix := strings.SplitN(candidate, "**", 2)[0]
			if prefix != "" && strings.HasPrefix(changed, prefix) {
				return true
			}
		}
		if strings.ContainsAny(candidate, "*?[") {
			if matched, err := path.Match(candidate, changed); err == nil && matched {
				return true
			}
		}
	}
	return false
}

func normalizeGuardPath(value string) string {
	value = strings.TrimSpace(strings.Trim(value, "`"))
	value = strings.ReplaceAll(value, "\\", "/")
	value = strings.TrimPrefix(value, "./")
	if value == "" {
		return ""
	}
	return path.Clean(value)
}
