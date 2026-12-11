package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lindoelio/spec-driven-steroids/internal/state"
)

func guardFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".specs", "changes", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	brief := `# Change Brief

**Lane:** brief

## Intent
Demo.

## Implementation Plan
- [ ] 1. Do it
  - Change: x
  - Files: ` + "`src/a.ts`" + `
  - Verify: ` + "`printf ok`" + `
  - _Implements: REQ-1_
`
	if err := os.WriteFile(filepath.Join(root, ".specs", "changes", "demo", "brief.md"), []byte(brief), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", root).Run(); err != nil {
		t.Fatalf("git init: %v", err)
	}
	return root
}

func TestGuardIgnoresPreExistingUnrelatedChanges(t *testing.T) {
	root := guardFixture(t)
	if err := os.WriteFile(filepath.Join(root, "unrelated.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"guard", "demo", "--pre-approval", "--target-dir", root})
	if code != 0 {
		t.Fatalf("guard exited %d: %s", code, output)
	}
}

func TestGuardFlagsPlannedFiles(t *testing.T) {
	root := guardFixture(t)
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "a.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"guard", "demo", "--pre-approval", "--target-dir", root})
	if code != 1 {
		t.Fatalf("guard exited %d, want 1: %s", code, output)
	}
	if !strings.Contains(output, "src/a.ts") {
		t.Fatalf("guard did not name the planned file: %s", output)
	}
}

func TestPlannedFilesReadsTheFullLane(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".specs", "changes", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	tasks := `# Implementation Tasks

## Phase 1: Work
- [ ] 1.1 Do it
  - Change: x
  - Files: ` + "`src/b.ts`" + `
  - Verify: ` + "`printf ok`" + `
  - _Implements: DES-1_
`
	if err := os.WriteFile(filepath.Join(root, ".specs", "changes", "demo", "tasks.md"), []byte(tasks), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := plannedFiles(root, "demo", state.State{Lane: state.LaneFull})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0] != "src/b.ts" {
		t.Fatalf("planned files = %v", files)
	}
}

func TestGuardFallsBackWhenThePlanHasNoFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".specs", "changes", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	brief := "# Change Brief\n\n**Lane:** brief\n\n## Intent\nDemo.\n"
	if err := os.WriteFile(filepath.Join(root, ".specs", "changes", "demo", "brief.md"), []byte(brief), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", root).Run(); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "unrelated.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"guard", "demo", "--pre-approval", "--target-dir", root})
	if code != 1 {
		t.Fatalf("fallback guard exited %d, want 1: %s", code, output)
	}
}

func TestGuardFlagsPlannedFilesInTheFullLane(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".specs", "changes", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	tasks := "# Implementation Tasks\n\n## Phase 1: Work\n- [ ] 1.1 Do it\n  - Change: x\n  - Files: `src/b.ts`\n  - Verify: `printf ok`\n  - _Implements: DES-1_\n"
	if err := os.WriteFile(filepath.Join(root, ".specs", "changes", "demo", "tasks.md"), []byte(tasks), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", root).Run(); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "b.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"guard", "demo", "--pre-approval", "--target-dir", root})
	if code != 1 {
		t.Fatalf("full-lane guard exited %d, want 1: %s", code, output)
	}
	if !strings.Contains(output, "src/b.ts") {
		t.Fatalf("guard did not name the full-lane planned file: %s", output)
	}
}

func TestGuardFallsBackDuringGrooming(t *testing.T) {
	root := t.TempDir()
	if err := exec.Command("git", "init", root).Run(); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".specs", "changes", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "unrelated.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"guard", "demo", "--pre-approval", "--target-dir", root})
	if code != 1 {
		t.Fatalf("guard exited %d, want the conservative fallback: %s", code, output)
	}
}
