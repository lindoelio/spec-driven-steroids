package validate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lindoelio/spec-driven-steroids/internal/projectconfig"
	"github.com/lindoelio/spec-driven-steroids/internal/state"
	"github.com/lindoelio/spec-driven-steroids/internal/validate/shared"
)

var (
	semanticTaskPattern     = regexp.MustCompile(`^- \[([ ~x])\]\s+(\d+\.\d+|\d+)\.?\s+(.+)$`)
	semanticPhasePattern    = regexp.MustCompile(`(?i)^##\s*Phase\s+\d+\s*:\s*(.+)$`)
	semanticFilesPattern    = regexp.MustCompile(`(?im)^\s*-\s+Files:\s+(.+)$`)
	semanticVerifyPattern   = regexp.MustCompile(`(?im)^\s*-\s+Verify:\s+(.+)$`)
	semanticEvidencePattern = regexp.MustCompile(`(?im)^\s*-\s+Evidence:\s+(.+)$`)
	semanticTestTypePattern = regexp.MustCompile(`(?im)^\s*-\s+Test type:\s*(.+)$`)
	semanticBacktickPattern = regexp.MustCompile("`([^`]+)`")
	semanticOpenQuestions   = regexp.MustCompile(`(?im)^##\s+Open Questions\b`)
	semanticImplements      = regexp.MustCompile(`(?i)_Implements:\s*([^_\n]+)_`)
)

type semanticTask struct {
	id         string
	title      string
	block      string
	status     byte
	line       int
	files      string
	filePaths  []string
	verify     string
	verifyCmd  string
	evidence   string
	testType   string
	isTest     bool
	checkpoint bool
}

// ApplySemantic adds the strict semantic checks to a spec result. Structural
// validation has already run; this function only blocks on contradictions and
// missing evidence, never on taste.
func ApplySemantic(result *Result, projectRoot, slug, lane string) {
	dir := filepath.Join(projectRoot, ".specs", "changes", slug)
	contents := map[string]string{}
	for _, name := range []string{"brief.md", "requirements.md", "design.md", "tasks.md"} {
		if raw, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			contents[name] = string(raw)
		}
	}

	for name, content := range contents {
		if semanticOpenQuestions.MatchString(content) {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", name+" contains a forbidden Open Questions section; resolve questions with the user before writing the artifact").
				Set("suggestedFix", "Remove ## Open Questions and record resolved decisions in the artifact or ask the user now.").
				Set("skillDocLink", SKILL_DOC_REQUIREMENTS))
		}
		if hasProsePlaceholder(content) {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", name+" still contains an unresolved placeholder").
				Set("suggestedFix", "Resolve the placeholder before presenting the artifact.").
				Set("skillDocLink", SKILL_DOC_REQUIREMENTS))
		}
	}

	if lane == "brief" {
		applyBriefSemantic(result, projectRoot, slug, contents["brief.md"])
	} else {
		applyFullSemantic(result, projectRoot, slug, contents["requirements.md"], contents["design.md"], contents["tasks.md"], contents)
	}

	// A plan approval that no longer matches the artifacts blocks strict
	// validation. During planning there is no approval yet, so this is inert.
	if value, err := state.Load(projectRoot, slug); err == nil {
		if _, ok := value.Approvals["plan"]; ok && !state.ApprovalMatches(projectRoot, value) {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Approval Error").
				Set("context", "The planning artifacts changed after the recorded approval").
				Set("suggestedFix", "Re-validate, review the change, and ask the user to approve the revised plan.").
				Set("skillDocLink", SKILL_DOC_BRIEF))
		}
	}

	result.Valid = len(result.Errors) == 0
}

func applyBriefFileSemantic(result *Result, content string, root string) {
	if semanticOpenQuestions.MatchString(content) {
		result.Errors = append(result.Errors, *shared.NewIssue("error").
			Set("errorType", "Semantic Error").
			Set("context", "brief.md contains a forbidden Open Questions section; resolve questions with the user before writing the brief").
			Set("suggestedFix", "Remove ## Open Questions and record resolved decisions in the brief."))
	}
	if hasProsePlaceholder(content) {
		result.Errors = append(result.Errors, *shared.NewIssue("error").
			Set("errorType", "Semantic Error").
			Set("context", "brief.md still contains an unresolved placeholder").
			Set("suggestedFix", "Resolve the placeholder before presenting the brief."))
	}
	checkTasks(result, parseSemanticTasks(content), root, declaredPathsFromBrief(content))
	result.Valid = len(result.Errors) == 0
}

func applyBriefSemantic(result *Result, projectRoot, slug, brief string) {
	tasks := parseSemanticTasks(brief)
	checkTasks(result, tasks, projectRoot, declaredPathsFromBrief(brief))
	checkRequirementCoverage(result, shared.ExtractAcceptanceCriteriaRefs(brief), nil, tasks, true)
}

func applyFullSemantic(result *Result, projectRoot, slug, requirements, design, tasksContent string, contents map[string]string) {
	tasks := parseSemanticTasks(tasksContent)
	checkTasks(result, tasks, projectRoot, declaredPathsFromDesign(design))

	criteria := shared.ExtractAcceptanceCriteriaRefs(requirements)
	designRefs := shared.ExtractRequirementRefs(design)
	testRefs := make([]string, 0, len(criteria))
	implementationRefs := make([]string, 0, len(criteria))
	for _, task := range tasks {
		refs := taskRequirementRefs(task)
		if task.isTest {
			testRefs = append(testRefs, refs...)
		} else if !task.checkpoint {
			implementationRefs = append(implementationRefs, refs...)
		}
	}

	for _, criterion := range criteria {
		if !containsString(designRefs, criterion) {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", criterion+" is not linked to any design element").
				Set("suggestedFix", "Add "+criterion+" to the _Implements line of a design element.").
				Set("skillDocLink", SKILL_DOC_DESIGN))
		}
		if !containsString(testRefs, criterion) {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", criterion+" has no behavioral test task").
				Set("suggestedFix", "Add a Test: task with _Implements: "+criterion+"_.").
				Set("skillDocLink", SKILL_DOC_TASKS))
		}
	}

	// Every design element must be implemented by at least one task. The
	// structural spec validator already checks this; keep the semantic table
	// for the coverage report.
	coverage := make([]*shared.Object, 0, len(criteria))
	for _, criterion := range criteria {
		entry := shared.NewObject()
		entry.Set("requirement", criterion).
			Set("design", containsString(designRefs, criterion)).
			Set("task", containsString(implementationRefs, criterion)).
			Set("test", containsString(testRefs, criterion))
		coverage = append(coverage, entry)
	}
	result.set("coverage", coverage)
}

func checkTasks(result *Result, tasks []semanticTask, root string, declared map[string]string) {
	for _, task := range tasks {
		if task.checkpoint {
			continue
		}
		if strings.TrimSpace(task.files) == "" {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", "Task "+task.id+" has no Files field").
				Set("suggestedFix", "Add - Files: with one or more backticked paths.").
				Set("line", task.line).
				Set("skillDocLink", SKILL_DOC_TASKS))
		}
		if strings.TrimSpace(task.verify) == "" {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", "Task "+task.id+" has no Verify field").
				Set("suggestedFix", "Add - Verify: with a command or an observable Check.").
				Set("line", task.line).
				Set("skillDocLink", SKILL_DOC_TASKS))
		}
		if task.status == 'x' && strings.TrimSpace(task.evidence) == "" {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", "Task "+task.id+" is marked complete without Evidence").
				Set("suggestedFix", "Record the observed command or check result in - Evidence:.").
				Set("line", task.line).
				Set("skillDocLink", SKILL_DOC_TASKS))
		}
		if task.isTest && strings.TrimSpace(task.testType) == "" {
			result.Errors = append(result.Errors, *shared.NewIssue("error").
				Set("errorType", "Semantic Error").
				Set("context", "Test task "+task.id+" has no Test type").
				Set("suggestedFix", "Add - Test type: unit, integration, or e2e.").
				Set("line", task.line).
				Set("skillDocLink", SKILL_DOC_TASKS))
		}
		for _, filePath := range task.filePaths {
			if message := validateTaskPath(root, filePath, declared); message != "" {
				result.Errors = append(result.Errors, *shared.NewIssue("error").
					Set("errorType", "Semantic Error").
					Set("context", "Task "+task.id+": "+message).
					Set("suggestedFix", "Correct the path or declare it as New in Repository Evidence/Required Touchpoints.").
					Set("line", task.line).
					Set("skillDocLink", SKILL_DOC_TASKS))
			}
		}
		if task.verify != "" {
			resolution := resolveVerify(root, task.verify)
			if !resolution.known {
				issue := shared.NewIssue("warning").
					Set("message", "Task "+task.id+" verification is not resolved: "+resolution.reason).
					Set("line", task.line)
				if resolution.blocking {
					issue = shared.NewIssue("error").
						Set("errorType", "Semantic Error").
						Set("context", "Task "+task.id+" verification does not resolve: "+resolution.reason).
						Set("suggestedFix", "Use a declared script, Makefile target, CI command, or an explicit Check.").
						Set("line", task.line).
						Set("skillDocLink", SKILL_DOC_TASKS)
				}
				if resolution.blocking {
					result.Errors = append(result.Errors, *issue)
				} else {
					result.Warnings = append(result.Warnings, *issue)
				}
			}
		}
	}
}

func checkRequirementCoverage(result *Result, criteria []string, designRefs []string, tasks []semanticTask, brief bool) {
	if len(criteria) == 0 {
		return
	}
	testRefs := make([]string, 0, len(criteria))
	for _, task := range tasks {
		if task.isTest {
			testRefs = append(testRefs, taskRequirementRefs(task)...)
		}
	}
	for _, criterion := range criteria {
		if len(designRefs) > 0 && !containsString(designRefs, criterion) {
			continue
		}
		if !containsString(testRefs, criterion) {
			result.Warnings = append(result.Warnings, *shared.NewIssue("warning").
				Set("message", criterion+" has no dedicated test task in the brief"))
		}
	}
}

func parseSemanticTasks(content string) []semanticTask {
	lines := strings.Split(content, "\n")
	phase := ""
	var tasks []semanticTask
	for index := 0; index < len(lines); index++ {
		line := lines[index]
		if match := semanticPhasePattern.FindStringSubmatch(line); match != nil {
			phase = match[1]
			continue
		}
		match := semanticTaskPattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		blockLines := []string{line}
		for next := index + 1; next < len(lines); next++ {
			if semanticTaskPattern.MatchString(lines[next]) || semanticPhasePattern.MatchString(lines[next]) {
				break
			}
			blockLines = append(blockLines, lines[next])
		}
		block := strings.Join(blockLines, "\n")
		task := semanticTask{
			id:       match[2],
			title:    strings.TrimSpace(match[3]),
			block:    block,
			status:   match[1][0],
			line:     index + 1,
			files:    firstSemanticCapture(semanticFilesPattern, block),
			verify:   firstSemanticCapture(semanticVerifyPattern, block),
			evidence: firstSemanticCapture(semanticEvidencePattern, block),
			testType: firstSemanticCapture(semanticTestTypePattern, block),
		}
		task.filePaths = semanticPaths(task.files)
		task.verifyCmd = firstSemanticBacktick(task.verify)
		task.isTest = strings.HasPrefix(strings.ToLower(task.title), "test:") || strings.Contains(strings.ToLower(phase), "acceptance criteria testing")
		task.checkpoint = strings.Contains(strings.ToLower(phase), "final checkpoint") || strings.Contains(strings.ToLower(phase), "final verification")
		tasks = append(tasks, task)
	}
	return tasks
}

func taskRequirementRefs(task semanticTask) []string {
	match := semanticImplements.FindStringSubmatch(task.block)
	if match == nil {
		return nil
	}
	return shared.ExtractRequirementRefs(match[1])
}

func firstSemanticCapture(pattern *regexp.Regexp, value string) string {
	match := pattern.FindStringSubmatch(value)
	if match == nil {
		return ""
	}
	return strings.TrimSpace(match[1])
}

func verifyCommandKnown(value string) bool {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), "check:") {
		return true
	}
	commands := semanticBacktickPattern.FindAllStringSubmatch(value, -1)
	if len(commands) == 0 {
		return false
	}
	command := strings.TrimSpace(commands[0][1])
	first := strings.Fields(command)
	if len(first) == 0 {
		return false
	}
	known := map[string]bool{
		"go": true, "npm": true, "npx": true, "pnpm": true, "yarn": true,
		"cargo": true, "pytest": true, "python": true, "python3": true,
		"node": true, "make": true, "bash": true, "sh": true, "docker": true,
		"git": true, "dotnet": true, "mvn": true, "gradle": true,
		"printf": true, "echo": true, "cat": true, "ls": true, "test": true, "true": true,
	}
	if known[first[0]] {
		return true
	}
	config := projectconfig.Load(workingDirectory())
	for _, configured := range []string{config.Fast(), config.Full()} {
		if configured != "" && strings.Contains(configured, first[0]) {
			return true
		}
	}
	return false
}

// readScriptNames returns the script names of package.json, used only to make
// the command warning less noisy.
func readScriptNames(root string) []string {
	raw, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return nil
	}
	var value struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(raw, &value) != nil {
		return nil
	}
	names := make([]string, 0, len(value.Scripts))
	for name := range value.Scripts {
		names = append(names, name)
	}
	return names
}
