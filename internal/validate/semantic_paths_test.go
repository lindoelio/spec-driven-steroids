package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateTaskPathResolvesExistingAndNew(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "existing.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	declared := map[string]string{"src/new.ts": "new"}
	if message := validateTaskPath(root, "src/existing.ts", declared); message != "" {
		t.Fatalf("existing path rejected: %s", message)
	}
	if message := validateTaskPath(root, "src/new.ts", declared); message != "" {
		t.Fatalf("declared new path rejected: %s", message)
	}
	if message := validateTaskPath(root, "src/missing.ts", declared); message == "" {
		t.Fatal("missing undeclared path was accepted")
	}
}

func TestResolveVerifyAgainstScriptsAndMake(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"scripts":{"test":"go test ./...","lint":"gofmt -l ."}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Makefile"), []byte("test:\n\tgo test ./...\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		command  string
		known    bool
		blocking bool
	}{
		{"`pnpm test`", true, false},
		{"`pnpm run lint`", true, false},
		{"`pnpm run missing`", false, true},
		{"`make test`", true, false},
		{"`make missing`", false, true},
		{"`printf ok`", true, false},
		{"Check: file exists => yes", true, false},
	}
	for _, test := range cases {
		resolution := resolveVerify(root, test.command)
		if resolution.known != test.known || resolution.blocking != test.blocking {
			t.Errorf("%s: got known=%v blocking=%v reason=%q", test.command, resolution.known, resolution.blocking, resolution.reason)
		}
	}
}

func TestDeclaredPathsFromDesignTable(t *testing.T) {
	content := "### Required Touchpoints\n\n| File Path | Status | Evidence | Purpose | Implements |\n|---|---|---|---|---|\n| src/a.ts | New | Planned | A | DES-1 |\n| src/b.ts | Existing | Read | B | DES-1 |\n\n### Out of Scope\n"
	declared := declaredPathsFromDesign(content)
	if declared["src/a.ts"] != "new" || declared["src/b.ts"] != "existing" {
		t.Fatalf("unexpected declared paths: %v", declared)
	}
}

func TestBriefSemanticRejectsMissingPathAndMissingScript(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"scripts":{"test":"go test ./..."}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "a.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	content := `# Change Brief

**Lane:** brief

## Repository Evidence
- Existing: ` + "`src/a.ts`" + ` - existing
- New: ` + "`src/new.ts`" + ` - new

## Implementation Plan
- [ ] 1. Existing
  - Change: x
  - Files: ` + "`src/a.ts`" + `
  - Verify: ` + "`pnpm test`" + `
  - _Implements: REQ-1_
- [ ] 2. New
  - Change: x
  - Files: ` + "`src/new.ts`" + `
  - Verify: ` + "`pnpm run missing`" + `
  - _Implements: REQ-1_
- [ ] 3. Missing
  - Change: x
  - Files: ` + "`src/missing.ts`" + `
  - Verify: ` + "`printf ok`" + `
  - _Implements: REQ-1_
`
	result := Result{Valid: true}
	applyBriefFileSemantic(&result, content, root)
	foundMissingPath := strings.Contains(issueText(result), "src/missing.ts")
	foundMissingScript := strings.Contains(issueText(result), "no script missing")
	if !foundMissingPath || !foundMissingScript {
		t.Fatalf("missing expected findings: %s", issueText(result))
	}
}

func issueText(result Result) string {
	var builder strings.Builder
	for _, issue := range result.Errors {
		builder.WriteString(issue.Context)
		builder.WriteString("\n")
	}
	for _, issue := range result.Warnings {
		builder.WriteString(issue.Message)
		builder.WriteString("\n")
	}
	return builder.String()
}

func TestResolveVerifyAgainstCI(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".github", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".github", "workflows", "ci.yml"), []byte("jobs:\n  test:\n    steps:\n      - run: custom-lint --strict\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resolution := resolveVerify(root, "`custom-lint --strict`")
	if !resolution.known {
		t.Fatalf("CI command was not resolved: %s", resolution.reason)
	}
}

func TestDeclaredExistingPathMustExist(t *testing.T) {
	root := t.TempDir()
	declared := map[string]string{"src/gone.ts": "existing"}
	message := validateTaskPath(root, "src/gone.ts", declared)
	if message == "" {
		t.Fatal("a declared Existing path that is missing was accepted")
	}
}

func TestBriefStrictRejectsStaleExistingEvidence(t *testing.T) {
	root := t.TempDir()
	content := "# Change Brief\n\n**Lane:** brief\n\n## Repository Evidence\n- Existing: `src/gone.ts` - stale\n- New: `src/new.ts` - new\n\n## Implementation Plan\n- [ ] 1. Work\n  - Change: x\n  - Files: `src/new.ts`\n  - Verify: `printf ok`\n  - _Implements: REQ-1_\n"
	result := Result{Valid: true}
	applyBriefFileSemantic(&result, content, root)
	if !strings.Contains(issueText(result), "src/gone.ts") {
		t.Fatalf("stale Existing evidence was accepted: %s", issueText(result))
	}
}

func TestDeclaredExistingPathIsValidatedWithoutATask(t *testing.T) {
	root := t.TempDir()
	result := Result{Valid: true}
	validateDeclaredPaths(&result, root, map[string]string{"src/gone.ts": "existing"}, "design.md Required Touchpoints", SKILL_DOC_DESIGN, nil)
	if !strings.Contains(issueText(result), "src/gone.ts") {
		t.Fatalf("stale declared Existing path was accepted: %s", issueText(result))
	}
}

func TestFullStrictRejectsStaleExistingTouchpoint(t *testing.T) {
	root := t.TempDir()
	requirements := "# Requirements Document\n\n### REQ-1: X\n\n#### Acceptance Criteria\n1.1 THE toolkit SHALL work.\n"
	design := `### Required Touchpoints

| File Path | Status | Evidence | Purpose | Implements |
|-----------|--------|----------|---------|------------|
| src/gone.ts | Existing | Read | X | DES-1 |
| src/new.ts | New | Planned | X | DES-1 |
| tests/x_test.go | New | Planned | X | DES-1 |

_Implements: REQ-1.1_
`
	tasks := `## Phase 1: Work

- [ ] 1.1 Do X
  - Change: X
  - Files: ` + "`src/new.ts`" + `
  - Verify: ` + "`printf ok`" + `
  - _Implements: DES-1, REQ-1.1_

- [ ] 1.2 Test: X
  - Change: X
  - Files: ` + "`tests/x_test.go`" + `
  - Verify: ` + "`printf ok`" + `
  - Test type: unit
  - _Implements: REQ-1.1_

## Phase 2: Final Verification

- [ ] 2.1 Verify
  - Change: X
  - _Implements: All requirements_
`
	result := Result{Valid: true}
	applyFullSemantic(&result, root, "demo", requirements, design, tasks, map[string]string{})
	if !strings.Contains(issueText(result), "src/gone.ts") {
		t.Fatalf("stale design Existing path was accepted: %s", issueText(result))
	}
}

func TestBriefAssumptionsAreOptionalAndValidated(t *testing.T) {
	base := "# Change Brief\n\n**Lane:** brief\n\n## Intent\nDemo.\n\n## Non-Goals\n- None.\n\n## Acceptance Criteria\n- REQ-1: Works.\n\n## Repository Evidence\n- New: `src/a.txt` - output.\n\n## Implementation Plan\n- [ ] 1. Write it\n  - Change: Write.\n  - Files: `src/a.txt`\n  - Verify: `printf ok`\n  - _Implements: REQ-1_\n\n## Final Verification\n- `printf ok`\n"
	if result := VerifyBriefFile(base); !result.Valid {
		t.Fatalf("a brief without Assumptions was rejected: %v", result.Errors)
	}
	withAssumptions := strings.Replace(base, "## Acceptance Criteria", "## Assumptions\n\n- The output is a plain file.\n\n## Acceptance Criteria", 1)
	if result := VerifyBriefFile(withAssumptions); !result.Valid {
		t.Fatalf("a brief with Assumptions was rejected: %v", result.Errors)
	}
	empty := strings.Replace(base, "## Acceptance Criteria", "## Assumptions\n\n## Acceptance Criteria", 1)
	if result := VerifyBriefFile(empty); result.Valid {
		t.Fatal("an empty Assumptions section was accepted")
	}
}
