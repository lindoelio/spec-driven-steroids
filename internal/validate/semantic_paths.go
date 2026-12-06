package validate

import (
	"encoding/json"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lindoelio/spec-driven-steroids/internal/projectconfig"
)

var (
	briefEvidencePattern = regexp.MustCompile("(?im)^\\s*-\\s+(Existing|New):\\s+`([^`]+)`")
	tableRowPattern      = regexp.MustCompile(`^\s*\|(.+)\|\s*$`)
	makeTargetPattern    = regexp.MustCompile(`(?m)^([A-Za-z0-9_.-]+)\s*:`)
	shellSplitPattern    = regexp.MustCompile(`\s*(?:&&|\|\||;|\|)\s*`)
)

type verifyResolution struct {
	known    bool
	blocking bool
	reason   string
}

func semanticPaths(files string) []string {
	matches := semanticBacktickPattern.FindAllStringSubmatch(files, -1)
	paths := make([]string, 0, len(matches))
	for _, match := range matches {
		if value := strings.TrimSpace(match[1]); value != "" {
			paths = append(paths, value)
		}
	}
	if len(paths) == 0 {
		for _, value := range strings.Split(files, ",") {
			if trimmed := strings.TrimSpace(strings.Trim(value, "`")); trimmed != "" {
				paths = append(paths, trimmed)
			}
		}
	}
	return paths
}

func firstSemanticBacktick(value string) string {
	match := semanticBacktickPattern.FindStringSubmatch(value)
	if match == nil {
		return ""
	}
	return strings.TrimSpace(match[1])
}

func declaredPathsFromBrief(content string) map[string]string {
	declared := map[string]string{}
	for _, match := range briefEvidencePattern.FindAllStringSubmatch(content, -1) {
		declared[normalizeTaskPath(match[2])] = strings.ToLower(match[1])
	}
	return declared
}

func declaredPathsFromDesign(content string) map[string]string {
	declared := map[string]string{}
	section := extractSemanticSection(content, "Required Touchpoints")
	for _, line := range strings.Split(section, "\n") {
		match := tableRowPattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		cells := strings.Split(match[1], "|")
		if len(cells) < 2 {
			continue
		}
		filePath := normalizeTaskPath(cells[0])
		status := strings.ToLower(strings.TrimSpace(cells[1]))
		if filePath == "" || filePath == "file path" || strings.HasPrefix(filePath, "---") {
			continue
		}
		if status == "new" || status == "existing" {
			declared[filePath] = status
		}
	}
	return declared
}

func extractSemanticSection(content, heading string) string {
	lines := strings.Split(content, "\n")
	start := -1
	for index, line := range lines {
		if strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(line, "###")), heading) {
			start = index
			break
		}
	}
	if start < 0 {
		return ""
	}
	end := len(lines)
	for index := start + 1; index < len(lines); index++ {
		trimmed := strings.TrimSpace(lines[index])
		if strings.HasPrefix(trimmed, "### ") || strings.HasPrefix(trimmed, "## ") {
			end = index
			break
		}
	}
	return strings.Join(lines[start+1:end], "\n")
}

func validateTaskPath(root, raw string, declared map[string]string) string {
	filePath := normalizeTaskPath(raw)
	if filePath == "" {
		return ""
	}
	if filepath.IsAbs(filePath) || strings.HasPrefix(filePath, "..") {
		return "path " + filePath + " escapes the repository root"
	}
	status := declared[filePath]
	if strings.ContainsAny(filePath, "*?[") {
		matches, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(filePath)))
		if err == nil && len(matches) > 0 {
			return ""
		}
		if status == "new" {
			return ""
		}
		return "path " + filePath + " matches no file and is not declared New"
	}
	if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(filePath))); err == nil {
		if info.IsDir() {
			return ""
		}
		return ""
	}
	if status == "new" {
		return ""
	}
	if status == "existing" {
		return "path " + filePath + " is declared Existing but does not exist"
	}
	return "path " + filePath + " does not exist and is not declared New"
}

func normalizeTaskPath(value string) string {
	value = strings.TrimSpace(strings.Trim(value, "`"))
	value = strings.ReplaceAll(value, "\\", "/")
	value = strings.TrimPrefix(value, "./")
	if value == "" {
		return ""
	}
	return path.Clean(value)
}

func projectRootFromBriefPath(briefPath string) string {
	current := filepath.Dir(briefPath)
	for current != filepath.Dir(current) {
		if filepath.Base(current) == ".specs" {
			return filepath.Dir(current)
		}
		current = filepath.Dir(current)
	}
	return workingDirectory()
}

func resolveVerify(root, value string) verifyResolution {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), "check:") {
		return verifyResolution{known: true}
	}
	command := firstSemanticBacktick(value)
	if command == "" {
		return verifyResolution{reason: "no backticked command or Check form"}
	}
	config := projectconfig.Load(root)
	for _, configured := range []string{config.Fast(), config.Full()} {
		if configured != "" && (configured == command || strings.Contains(configured, command)) {
			return verifyResolution{known: true}
		}
	}
	segments := shellSplitPattern.Split(command, -1)
	for _, segment := range segments {
		if strings.TrimSpace(segment) == "" {
			continue
		}
		if resolution := resolveVerifySegment(root, segment); !resolution.known {
			return resolution
		}
	}
	return verifyResolution{known: true}
}

func resolveVerifySegment(root, command string) verifyResolution {
	fields := strings.Fields(command)
	for len(fields) > 0 && strings.Contains(fields[0], "=") {
		fields = fields[1:]
	}
	if len(fields) == 0 {
		return verifyResolution{known: true}
	}
	first := fields[0]
	args := fields[1:]

	switch first {
	case "npm", "pnpm", "yarn", "bun":
		script := ""
		if len(args) > 0 {
			if args[0] == "run" && len(args) > 1 {
				script = args[1]
			} else if args[0] == "test" || args[0] == "build" || args[0] == "lint" || args[0] == "typecheck" || args[0] == "format" {
				script = args[0]
			}
		}
		if script == "" {
			return verifyResolution{known: true}
		}
		scripts, err := packageScripts(root)
		if err != nil {
			return verifyResolution{blocking: true, reason: "cannot read package.json: " + err.Error()}
		}
		if _, ok := scripts[script]; !ok {
			return verifyResolution{blocking: true, reason: "package.json has no script " + script}
		}
		return verifyResolution{known: true}

	case "make":
		target := "all"
		if len(args) > 0 {
			target = args[0]
		}
		if !makeTarget(root, target) {
			return verifyResolution{blocking: true, reason: "Makefile has no target " + target}
		}
		return verifyResolution{known: true}

	case "go":
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
			return verifyResolution{blocking: true, reason: "go command requires go.mod"}
		}
		return verifyResolution{known: true}

	case "cargo":
		if _, err := os.Stat(filepath.Join(root, "Cargo.toml")); err != nil {
			return verifyResolution{blocking: true, reason: "cargo command requires Cargo.toml"}
		}
		return verifyResolution{known: true}

	case "node":
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") && !fileExists(filepath.Join(root, args[0])) {
			return verifyResolution{blocking: true, reason: "node script " + args[0] + " does not exist"}
		}
		return verifyResolution{known: true}

	case "bash", "sh":
		if len(args) > 0 && args[0] != "-c" && !fileExists(filepath.Join(root, args[0])) {
			return verifyResolution{blocking: true, reason: "shell script " + args[0] + " does not exist"}
		}
		return verifyResolution{known: true}

	case "python", "python3", "pytest":
		if _, err := exec.LookPath(first); err != nil {
			return verifyResolution{reason: first + " is not available in this environment"}
		}
		return verifyResolution{known: true}

	case "dotnet", "mvn", "gradle":
		if _, err := exec.LookPath(first); err != nil {
			return verifyResolution{reason: first + " is not available in this environment"}
		}
		return verifyResolution{known: true}

	case "git", "docker", "printf", "echo", "cat", "ls", "test", "true":
		return verifyResolution{known: true}
	}

	if _, err := exec.LookPath(first); err == nil {
		return verifyResolution{known: true}
	}
	if ciContainsCommand(root, command) {
		return verifyResolution{known: true}
	}
	return verifyResolution{reason: "command " + first + " is not a declared script, target, executable, or CI command"}
}

func packageScripts(root string) (map[string]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return nil, err
	}
	var value struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	if value.Scripts == nil {
		value.Scripts = map[string]string{}
	}
	return value.Scripts, nil
}

func makeTarget(root, target string) bool {
	raw, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		return false
	}
	for _, match := range makeTargetPattern.FindAllStringSubmatch(string(raw), -1) {
		if match[1] == target {
			return true
		}
	}
	return false
}

func ciContainsCommand(root, command string) bool {
	candidates := []string{
		filepath.Join(root, ".gitlab-ci.yml"),
		filepath.Join(root, "Makefile"),
	}
	workflowDir := filepath.Join(root, ".github", "workflows")
	if entries, err := os.ReadDir(workflowDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && (strings.HasSuffix(entry.Name(), ".yml") || strings.HasSuffix(entry.Name(), ".yaml")) {
				candidates = append(candidates, filepath.Join(workflowDir, entry.Name()))
			}
		}
	}
	for _, candidate := range candidates {
		raw, err := os.ReadFile(candidate)
		if err != nil {
			continue
		}
		if strings.Contains(string(raw), command) {
			return true
		}
	}
	return false
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
