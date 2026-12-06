package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func verifyFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".specs", "changes", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".sds"), 0o755); err != nil {
		t.Fatal(err)
	}
	brief := `# Change Brief

**Lane:** brief

## Intent
Demo.

## Implementation Plan
- [ ] 1. Do it
  - Change: x
  - Files: ` + "`src/a.txt`" + `
  - Verify: ` + "`printf ok`" + `
  - _Implements: REQ-1_
`
	if err := os.WriteFile(filepath.Join(root, ".specs", "changes", "demo", "brief.md"), []byte(brief), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestVerifyJSONIsParseable(t *testing.T) {
	root := verifyFixture(t)
	config := `{"verify":{"fast":"printf hello"}}`
	if err := os.WriteFile(filepath.Join(root, ".sds", "config.json"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"verify", "demo", "--fast", "--json", "--target-dir", root})
	if code != 0 {
		t.Fatalf("exit code = %d: %s", code, output)
	}
	var payload verifyPayload
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("verify --json is not parseable: %v\n%s", err, output)
	}
	if !payload.Passed || payload.ExitCode != 0 || !strings.Contains(payload.Output, "hello") {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestVerifyJSONFailureIsParseable(t *testing.T) {
	root := verifyFixture(t)
	config := `{"verify":{"fast":"false"}}`
	if err := os.WriteFile(filepath.Join(root, ".sds", "config.json"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"verify", "demo", "--fast", "--json", "--target-dir", root})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1: %s", code, output)
	}
	var payload verifyPayload
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("verify --json failure is not parseable: %v\n%s", err, output)
	}
	if payload.Passed || payload.ExitCode != 1 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestVerifyTaskWorksInTheBriefLane(t *testing.T) {
	root := verifyFixture(t)
	if _, err := os.Stat(filepath.Join(root, ".specs", "changes", "demo", "tasks.md")); !os.IsNotExist(err) {
		t.Fatal("the brief fixture unexpectedly has tasks.md")
	}
	output, code := runCapturing([]string{"verify", "demo", "--task", "1", "--target-dir", root})
	if code != 0 {
		t.Fatalf("exit code = %d: %s", code, output)
	}
	if !strings.Contains(output, "ok") {
		t.Fatalf("the task command did not run: %s", output)
	}
}

func TestVerifyTaskWorksInTheFullLane(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".specs", "changes", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	tasks := `# Implementation Tasks

## Overview
Demo.

## Phase 1: Work
- [ ] 1.1 Do it
  - Change: x
  - Files: ` + "`src/a.txt`" + `
  - Verify: ` + "`printf full`" + `
  - _Implements: DES-1_
`
	if err := os.WriteFile(filepath.Join(root, ".specs", "changes", "demo", "tasks.md"), []byte(tasks), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"verify", "demo", "--task", "1.1", "--target-dir", root})
	if code != 0 {
		t.Fatalf("exit code = %d: %s", code, output)
	}
	if !strings.Contains(output, "full") {
		t.Fatalf("the task command did not run: %s", output)
	}
}

func TestShellArgsSelectsThePlatformShell(t *testing.T) {
	if got := shellArgs("windows", "echo hi"); len(got) != 3 || got[0] != "cmd" || got[1] != "/C" {
		t.Fatalf("windows shell args = %v", got)
	}
	if got := shellArgs("linux", "echo hi"); len(got) != 3 || got[0] != "sh" || got[1] != "-c" {
		t.Fatalf("linux shell args = %v", got)
	}
}

func TestVerifyTextModeStreamsTheCommand(t *testing.T) {
	root := verifyFixture(t)
	config := `{"verify":{"fast":"printf hello"}}`
	if err := os.WriteFile(filepath.Join(root, ".sds", "config.json"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	output, code := runCapturing([]string{"verify", "demo", "--fast", "--target-dir", root})
	if code != 0 {
		t.Fatalf("exit code = %d: %s", code, output)
	}
	for _, want := range []string{"Verify: printf hello", "hello"} {
		if !strings.Contains(output, want) {
			t.Fatalf("text output does not contain %q: %s", want, output)
		}
	}
	if strings.Contains(output, `"passed"`) {
		t.Fatalf("text mode emitted a JSON payload: %s", output)
	}
}

func TestVerifyUnknownTaskFails(t *testing.T) {
	root := verifyFixture(t)
	output, code := runCapturing([]string{"verify", "demo", "--task", "9", "--target-dir", root})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1: %s", code, output)
	}
	if !strings.Contains(output, "no backticked Verify command") {
		t.Fatalf("unexpected error: %s", output)
	}
}
