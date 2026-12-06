package cli

import (
	"encoding/json"
	"fmt"
	"github.com/lindoelio/spec-driven-steroids/internal/cmdr"
	"github.com/lindoelio/spec-driven-steroids/internal/projectconfig"
	"github.com/lindoelio/spec-driven-steroids/internal/state"
	"os"
	"path/filepath"
)

// NewContextCommand builds the compact context-pack command.
func NewContextCommand() *cmdr.Command {
	cmd := cmdr.New("context")
	cmd.Description("Print a compact context pack for a phase")
	cmd.Argument("[slug]", "Change slug")
	cmd.OptionWithDefault("--phase <phase>", "Phase name", "")
	cmd.OptionWithDefault("--target-dir <path>", "Project root directory", "")
	cmd.Option("--json", "Emit JSON")
	cmd.Action(func(command *cmdr.Command, args []string) error {
		return runContext(command)
	})
	return cmd
}

func runContext(command *cmdr.Command) error {
	root := stateTargetDir(command)
	slug, err := stateSlug(command, root)
	if err != nil {
		return err
	}
	value, err := state.Load(root, slug)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, ".specs", "changes", slug)
	artifacts := []map[string]any{}
	for _, name := range []string{"brief.md", "requirements.md", "design.md", "tasks.md"} {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil {
			artifacts = append(artifacts, map[string]any{"path": path, "bytes": info.Size()})
		}
	}
	configValue := projectconfig.Load(root)
	guidelines := []string{}
	for _, name := range []string{"AGENTS.md", "ARCHITECTURE.md", "CONVENTIONS.md", "TESTING.md", "SECURITY.md"} {
		path := filepath.Join(root, name)
		if _, err := os.Stat(path); err == nil {
			guidelines = append(guidelines, path)
		}
	}
	phase := command.OptString("phase")
	if phase == "" {
		phase = string(value.Phase)
	}
	payload := map[string]any{
		"slug":       slug,
		"lane":       value.Lane,
		"phase":      phase,
		"strict":     value.Strict,
		"artifacts":  artifacts,
		"guidelines": guidelines,
		"verify": map[string]string{
			"fast": configValue.Fast(),
			"full": configValue.Full(),
		},
	}
	if command.OptBool("json") {
		raw, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, string(raw))
		return nil
	}
	fmt.Fprintf(os.Stdout, "# Context: %s\n\n", slug)
	fmt.Fprintf(os.Stdout, "Lane: %s | Phase: %s | Strict: %t\n", value.Lane, phase, value.Strict)
	fmt.Fprintln(os.Stdout, "\n## Artifacts")
	for _, artifact := range artifacts {
		fmt.Fprintf(os.Stdout, "- %s (%d bytes)\n", artifact["path"], artifact["bytes"])
	}
	fmt.Fprintln(os.Stdout, "\n## Verification")
	if configValue.Fast() == "" && configValue.Full() == "" {
		fmt.Fprintln(os.Stdout, "- no .sds/config.json commands; infer from the repository")
	} else {
		fmt.Fprintf(os.Stdout, "- fast: %s\n- full: %s\n", configValue.Fast(), configValue.Full())
	}
	fmt.Fprintln(os.Stdout, "\n## Guidelines")
	if len(guidelines) == 0 {
		fmt.Fprintln(os.Stdout, "- none found")
	} else {
		for _, path := range guidelines {
			fmt.Fprintf(os.Stdout, "- %s\n", path)
		}
	}
	fmt.Fprintln(os.Stdout, "\nLoad only the sections this phase needs; do targeted code search separately.")
	return nil
}
