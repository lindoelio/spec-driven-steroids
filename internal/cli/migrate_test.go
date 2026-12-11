package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/lindoelio/spec-driven-steroids/internal/manifest"
)

func migrationFixture(t *testing.T) (project, state string) {
	t.Helper()
	project = t.TempDir()
	state = t.TempDir()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve the working directory: %v", err)
	}
	if err := os.Chdir(project); err != nil {
		t.Fatalf("enter the project directory: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Fatalf("restore the working directory: %v", err)
		}
	})
	t.Setenv("SDS_CONFIG_DIR", state)
	return project, state
}

func writeRecordedFile(t *testing.T, path, content string) manifest.InstalledFile {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write the file: %v", err)
	}
	digest, err := manifest.HashFile(path)
	if err != nil {
		t.Fatalf("hash the file: %v", err)
	}
	return manifest.InstalledFile{Path: path, SHA256: digest}
}

func runInjectForTest(t *testing.T) injectionPayload {
	t.Helper()
	output, code := runCapturing([]string{"inject", "--platform", "claudecode", "--scope", "project", "--yes", "--json", "--templates", "bundled"})
	if code != 0 {
		t.Fatalf("inject exited %d:\n%s", code, output)
	}
	var payload injectionPayload
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("parse the inject payload: %v\n%s", err, output)
	}
	return payload
}

func TestInjectMigratesUnmodifiedStaleFiles(t *testing.T) {
	project, state := migrationFixture(t)
	root := filepath.Join(project, ".agents")
	stale := filepath.Join(root, "skills", "spec-driven-planner", "SKILL.md")
	record := writeRecordedFile(t, stale, "old planner")
	store := manifest.NewStore(filepath.Join(state, "installs"))
	if _, err := store.Write(&manifest.Manifest{
		Version: manifest.FormatVersion, Platform: "canonical", Kind: manifest.KindCanonical,
		Scope: "project", Root: root, SkillsRoot: filepath.Join(root, "skills"),
		Files: []manifest.InstalledFile{record},
	}); err != nil {
		t.Fatalf("write the manifest: %v", err)
	}

	payload := runInjectForTest(t)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("the stale file was not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "skills", "sds-planner", "SKILL.md")); err != nil {
		t.Fatalf("the new skill was not installed: %v", err)
	}
	if !payloadHas(payload, "Removed", stale) {
		t.Fatalf("the payload does not report the removal: %+v", payload.Results)
	}
}

func TestInjectPreservesModifiedStaleFiles(t *testing.T) {
	project, state := migrationFixture(t)
	root := filepath.Join(project, ".agents")
	stale := filepath.Join(root, "skills", "spec-driven-planner", "SKILL.md")
	record := writeRecordedFile(t, stale, "old planner")
	store := manifest.NewStore(filepath.Join(state, "installs"))
	if _, err := store.Write(&manifest.Manifest{
		Version: manifest.FormatVersion, Platform: "canonical", Kind: manifest.KindCanonical,
		Scope: "project", Root: root, SkillsRoot: filepath.Join(root, "skills"),
		Files: []manifest.InstalledFile{record},
	}); err != nil {
		t.Fatalf("write the manifest: %v", err)
	}
	if err := os.WriteFile(stale, []byte("user edit"), 0o644); err != nil {
		t.Fatalf("edit the stale file: %v", err)
	}

	payload := runInjectForTest(t)

	if _, err := os.Stat(stale); err != nil {
		t.Fatalf("the modified file was removed: %v", err)
	}
	if !payloadHas(payload, "Preserved", stale) {
		t.Fatalf("the payload does not report the preserved file: %+v", payload.Results)
	}
}

func TestInjectRemovesStalePlatformCommands(t *testing.T) {
	project, state := migrationFixture(t)
	root := filepath.Join(project, ".claude")
	stale := filepath.Join(root, "commands", "spec-driven.md")
	record := writeRecordedFile(t, stale, "old command")
	store := manifest.NewStore(filepath.Join(state, "installs"))
	if _, err := store.Write(&manifest.Manifest{
		Version: manifest.FormatVersion, Platform: "claudecode", Kind: manifest.KindPlatform,
		Scope: "project", Root: root, SkillsRoot: filepath.Join(root, "skills"),
		Files: []manifest.InstalledFile{record},
	}); err != nil {
		t.Fatalf("write the manifest: %v", err)
	}

	payload := runInjectForTest(t)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("the stale command was not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "commands")); !os.IsNotExist(err) {
		t.Fatalf("the empty commands directory was not pruned: %v", err)
	}
	if !payloadHas(payload, "Removed", stale) {
		t.Fatalf("the payload does not report the removal: %+v", payload.Results)
	}
}

func payloadHas(payload injectionPayload, field, path string) bool {
	for _, result := range payload.Results {
		values := result.Removed
		if field == "Preserved" {
			values = result.Preserved
		}
		for _, value := range values {
			if value == path {
				return true
			}
		}
	}
	return false
}

// TestInjectDoesNotRemoveAnotherProjectsInstall guards the reconciliation
// scope: every project has its own manifest in the shared config store, and
// injecting one project must not touch another one.
func TestInjectDoesNotRemoveAnotherProjectsInstall(t *testing.T) {
	state := t.TempDir()
	projectA := t.TempDir()
	projectB := t.TempDir()

	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve the working directory: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Fatalf("restore the working directory: %v", err)
		}
	})
	t.Setenv("SDS_CONFIG_DIR", state)

	if err := os.Chdir(projectA); err != nil {
		t.Fatalf("enter project A: %v", err)
	}
	runInjectForTest(t)
	aCanonical := filepath.Join(projectA, ".agents", "skills", "sds-planner", "SKILL.md")
	aPlatform := filepath.Join(projectA, ".claude", "skills", "sds-planner", "SKILL.md")
	for _, path := range []string{aCanonical, aPlatform} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("project A was not installed at %s: %v", path, err)
		}
	}

	if err := os.Chdir(projectB); err != nil {
		t.Fatalf("enter project B: %v", err)
	}
	runInjectForTest(t)

	for _, path := range []string{aCanonical, aPlatform} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("injecting project B removed project A's file %s: %v", path, err)
		}
	}
	bCanonical := filepath.Join(projectB, ".agents", "skills", "sds-planner", "SKILL.md")
	if _, err := os.Stat(bCanonical); err != nil {
		t.Fatalf("project B was not installed: %v", err)
	}
}
