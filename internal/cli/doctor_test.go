package cli

import (
	"encoding/json"
	"testing"

	"github.com/lindoelio/spec-driven-steroids/internal/prompts"
)

func TestDoctorReportsThePromptIdentity(t *testing.T) {
	t.Setenv("SDS_CONFIG_DIR", t.TempDir())
	output, code := runCapturing([]string{"doctor", "--format", "json"})
	if code != 0 {
		t.Fatalf("doctor exited %d: %s", code, output)
	}
	var payload struct {
		PromptVersion  string `json:"promptVersion"`
		PromptChecksum string `json:"promptChecksum"`
	}
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("parse doctor payload: %v\n%s", err, output)
	}
	if payload.PromptVersion != prompts.Version {
		t.Fatalf("promptVersion = %q, want %q", payload.PromptVersion, prompts.Version)
	}
	checksum, err := prompts.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	if payload.PromptChecksum != checksum {
		t.Fatalf("promptChecksum = %q, want %q", payload.PromptChecksum, checksum)
	}
}
