package validate

import (
	"testing"
)

func TestParseSemanticTasks(t *testing.T) {
	content := `## Phase 1: Work

- [x] 1.1 Add thing
  - Files: ` + "`src/a.go`" + `
  - Verify: ` + "`go test ./...`" + `
  - Evidence: ` + "`go test ./...`" + ` -> ok
  - _Implements: DES-1, REQ-1.1_

- [ ] 1.2 Test: behavior
  - Files: ` + "`src/a_test.go`" + `
  - Verify: ` + "`go test ./...`" + `
  - Test type: unit
  - _Implements: REQ-1.1_

## Phase 2: Final Checkpoint

- [ ] 2.1 Check
  - _Implements: All requirements_
`
	tasks := parseSemanticTasks(content)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	if tasks[0].status != 'x' || tasks[0].files == "" || tasks[0].evidence == "" {
		t.Fatalf("unexpected first task: %+v", tasks[0])
	}
	if !tasks[1].isTest || tasks[1].testType != "unit" {
		t.Fatalf("unexpected test task: %+v", tasks[1])
	}
	if !tasks[2].checkpoint {
		t.Fatalf("expected a checkpoint task: %+v", tasks[2])
	}
}

func TestApplyBriefFileSemanticRejectsPlaceholderAndMissingFields(t *testing.T) {
	content := "# Change Brief\n\n**Lane:** brief\n\n- [ ] 1.1 TODO\n  - _Implements: REQ-1_\n"
	result := Result{Valid: true}
	applyBriefFileSemantic(&result, content, t.TempDir())
	if result.Valid {
		t.Fatal("expected the brief to be invalid")
	}
	if len(result.Errors) < 3 {
		t.Fatalf("expected placeholder, Files and Verify errors, got %d", len(result.Errors))
	}
}

func TestParseSemanticTasksAcceptsBriefNumbering(t *testing.T) {
	content := "## Implementation Plan\n\n- [ ] 1. Do it\n  - Files: `x`\n  - Verify: `go test ./...`\n  - _Implements: REQ-1_\n"
	tasks := parseSemanticTasks(content)
	if len(tasks) != 1 || tasks[0].id != "1" {
		t.Fatalf("unexpected tasks: %+v", tasks)
	}
}
