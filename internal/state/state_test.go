package state

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, root, slug, name, content string) {
	t.Helper()
	dir := ChangeDir(root, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInferAndSave(t *testing.T) {
	root := t.TempDir()
	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n")
	value := Infer(root, "demo")
	if value.Lane != LaneBrief || value.Phase != PhasePlanning || !value.Strict {
		t.Fatalf("unexpected inferred state: %+v", value)
	}
	if err := Save(root, value); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root, "demo")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Lane != LaneBrief || loaded.Slug != "demo" {
		t.Fatalf("unexpected loaded state: %+v", loaded)
	}
}

func TestPlanHashIgnoresProgress(t *testing.T) {
	root := t.TempDir()
	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n\n## Implementation Plan\n\n- [ ] 1. Do it\n  - Change: x\n  - Files: `x`\n  - Verify: `go test ./...`\n  - _Implements: REQ-1_\n")
	value := Infer(root, "demo")
	first, err := PlanHash(root, value)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n\n## Implementation Plan\n\n- [x] 1. Do it\n  - Change: x\n  - Files: `x`\n  - Verify: `go test ./...`\n  - Evidence: `go test ./...` -> 1 passed\n  - _Implements: REQ-1_\n")
	second, err := PlanHash(root, value)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("progress invalidated the plan hash")
	}

	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n\n## Implementation Plan\n\n- [ ] 1. Do something else\n  - Change: y\n  - Files: `x`\n  - Verify: `go test ./...`\n  - _Implements: REQ-1_\n")
	third, err := PlanHash(root, value)
	if err != nil {
		t.Fatal(err)
	}
	if first == third {
		t.Fatal("a material plan change did not invalidate the hash")
	}
}

func TestApprovalMatches(t *testing.T) {
	root := t.TempDir()
	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n\n## Intent\n\nx\n")
	value := Infer(root, "demo")
	hash, err := PlanHash(root, value)
	if err != nil {
		t.Fatal(err)
	}
	value.Approvals["plan"] = Approval{At: "now", By: "user", Hash: hash}
	if !ApprovalMatches(root, value) {
		t.Fatal("a matching approval was reported stale")
	}
	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n\n## Intent\n\ny\n")
	if ApprovalMatches(root, value) {
		t.Fatal("a changed plan was still approved")
	}
}

func TestActiveSlugs(t *testing.T) {
	root := t.TempDir()
	write(t, root, "b", "brief.md", "# Change Brief\n")
	write(t, root, "a", "requirements.md", "# Requirements\n")
	slugs, err := ActiveSlugs(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(slugs) != 2 || slugs[0] != "a" || slugs[1] != "b" {
		t.Fatalf("unexpected slugs: %v", slugs)
	}
}

func TestPlanHashIgnoresLineEndings(t *testing.T) {
	root := t.TempDir()
	write(t, root, "demo", "brief.md", "# Change Brief\r\n\r\n**Lane:** brief\r\n\r\n## Intent\r\nDemo.\r\n")
	value := Infer(root, "demo")
	crlf, err := PlanHash(root, value)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n\n## Intent\nDemo.\n")
	lf, err := PlanHash(root, value)
	if err != nil {
		t.Fatal(err)
	}
	if crlf != lf {
		t.Fatalf("line endings changed the plan hash: %s != %s", crlf, lf)
	}
}

func TestApprovalSurvivesLineEndingChange(t *testing.T) {
	root := t.TempDir()
	write(t, root, "demo", "brief.md", "# Change Brief\r\n\r\n**Lane:** brief\r\n\r\n## Intent\r\nDemo.\r\n")
	value := Infer(root, "demo")
	hash, err := PlanHash(root, value)
	if err != nil {
		t.Fatal(err)
	}
	value.Approvals["plan"] = Approval{At: "now", By: "user", Hash: hash}
	write(t, root, "demo", "brief.md", "# Change Brief\n\n**Lane:** brief\n\n## Intent\nDemo.\n")
	if !ApprovalMatches(root, value) {
		t.Fatal("a line-ending conversion invalidated the approval")
	}
}

func TestInferStartsInGroomingWithoutArtifacts(t *testing.T) {
	root := t.TempDir()
	value := Infer(root, "demo")
	if value.Phase != PhaseGrooming {
		t.Fatalf("phase = %q, want grooming", value.Phase)
	}
	if value.Lane != LaneFull {
		t.Fatalf("lane = %q, want full", value.Lane)
	}
}

func TestInferMovesToPlanningWithTheFirstArtifact(t *testing.T) {
	root := t.TempDir()
	write(t, root, "demo", "requirements.md", "# Requirements Document\n")
	value := Infer(root, "demo")
	if value.Phase != PhasePlanning {
		t.Fatalf("phase = %q, want planning", value.Phase)
	}
}
