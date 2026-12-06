package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lindoelio/spec-driven-steroids/internal/cmdr"
	"github.com/lindoelio/spec-driven-steroids/internal/config"
	"github.com/lindoelio/spec-driven-steroids/internal/state"
)

// NewStatusCommand builds the state-aware status command.
func NewStatusCommand() *cmdr.Command {
	cmd := cmdr.New("status")
	cmd.Description("Show the lane, phase, approvals and next action of a change")
	cmd.Argument("[slug]", "Change slug")
	cmd.OptionWithDefault("--target-dir <path>", "Project root directory", "")
	cmd.Option("--json", "Emit JSON")
	cmd.Action(func(command *cmdr.Command, args []string) error {
		return runStatus(command)
	})
	return cmd
}

// NewNextCommand builds the advisory next-action command.
func NewNextCommand() *cmdr.Command {
	cmd := cmdr.New("next")
	cmd.Description("Print the next action of a change")
	cmd.Argument("[slug]", "Change slug")
	cmd.OptionWithDefault("--target-dir <path>", "Project root directory", "")
	cmd.Option("--json", "Emit JSON")
	cmd.Action(func(command *cmdr.Command, args []string) error {
		return runNext(command)
	})
	return cmd
}

// NewApproveCommand builds the approval command.
func NewApproveCommand() *cmdr.Command {
	cmd := cmdr.New("approve")
	cmd.Description("Record a human approval for a change")
	cmd.Argument("[slug]", "Change slug")
	cmd.OptionWithDefault("--phase <phase>", "Approval phase: plan or implementation", "plan")
	cmd.OptionWithDefault("--by <name>", "Approver name", "user")
	cmd.OptionWithDefault("--target-dir <path>", "Project root directory", "")
	cmd.Option("--json", "Emit JSON")
	cmd.Action(func(command *cmdr.Command, args []string) error {
		return runApprove(command)
	})
	return cmd
}

// NewGuardCommand builds the pre-approval guard.
func NewGuardCommand() *cmdr.Command {
	cmd := cmdr.New("guard")
	cmd.Description("Check that planning has not modified implementation files")
	cmd.Argument("[slug]", "Change slug")
	cmd.OptionWithDefault("--target-dir <path>", "Project root directory", "")
	cmd.Option("--pre-approval", "Check the pre-approval guard")
	cmd.Option("--json", "Emit JSON")
	cmd.Action(func(command *cmdr.Command, args []string) error {
		return runGuard(command)
	})
	return cmd
}

// NewAbandonCommand builds the abandon command.
func NewAbandonCommand() *cmdr.Command {
	cmd := cmdr.New("abandon")
	cmd.Description("Mark a change abandoned without deleting its artifacts")
	cmd.Argument("[slug]", "Change slug")
	cmd.OptionWithDefault("--target-dir <path>", "Project root directory", "")
	cmd.Option("--json", "Emit JSON")
	cmd.Action(func(command *cmdr.Command, args []string) error {
		return runAbandon(command)
	})
	return cmd
}

func runStatus(command *cmdr.Command) error {
	root := stateTargetDir(command)
	slug, err := stateSlug(command, root)
	if err != nil {
		return err
	}
	value, err := state.Load(root, slug)
	if err != nil {
		return err
	}
	next := nextAction(root, value)
	approval := "missing"
	if _, ok := value.Approvals["plan"]; ok {
		approval = "valid"
		if !state.ApprovalMatches(root, value) {
			approval = "stale"
		}
	}
	if command.OptBool("json") {
		payload := map[string]any{
			"slug":          slug,
			"lane":          value.Lane,
			"phase":         value.Phase,
			"strict":        value.Strict,
			"planApproval":  approval,
			"next":          next,
			"blocked":       value.Blocked,
			"stateFile":     state.Path(root, slug),
			"promptVersion": value.PromptVersion,
		}
		raw, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, string(raw))
		return nil
	}
	fmt.Fprintf(os.Stdout, "Slug: %s\n", bold(slug))
	fmt.Fprintf(os.Stdout, "Lane: %s\n", value.Lane)
	fmt.Fprintf(os.Stdout, "Phase: %s\n", value.Phase)
	fmt.Fprintf(os.Stdout, "Strict: %t\n", value.Strict)
	fmt.Fprintf(os.Stdout, "Plan approval: %s\n", approval)
	if value.Blocked != "" {
		fmt.Fprintf(os.Stdout, "Blocked: %s\n", red(value.Blocked))
	}
	fmt.Fprintf(os.Stdout, "Next: %s\n", next)
	return nil
}

func runNext(command *cmdr.Command) error {
	root := stateTargetDir(command)
	slug, err := stateSlug(command, root)
	if err != nil {
		return err
	}
	value, err := state.Load(root, slug)
	if err != nil {
		return err
	}
	next := nextAction(root, value)
	if command.OptBool("json") {
		raw, err := json.MarshalIndent(map[string]any{"slug": slug, "phase": value.Phase, "next": next}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, string(raw))
		return nil
	}
	fmt.Fprintln(os.Stdout, next)
	return nil
}

func runApprove(command *cmdr.Command) error {
	root := stateTargetDir(command)
	slug, err := stateSlug(command, root)
	if err != nil {
		return err
	}
	value, err := state.Load(root, slug)
	if err != nil {
		return err
	}
	phase := strings.ToLower(strings.TrimSpace(command.OptString("phase")))
	if phase == "" {
		phase = "plan"
	}
	hash, err := state.PlanHash(root, value)
	if err != nil {
		return fmt.Errorf("cannot compute the plan hash: %w", err)
	}
	approval := state.Approval{
		At:   time.Now().UTC().Format(time.RFC3339),
		By:   command.OptString("by"),
		Hash: hash,
	}
	if value.Approvals == nil {
		value.Approvals = map[string]state.Approval{}
	}
	switch phase {
	case "plan":
		value.Approvals["plan"] = approval
		value.Phase = state.PhaseApproved
	case "implementation":
		value.Approvals["implementation"] = approval
		value.Phase = state.PhaseDone
	default:
		return fmt.Errorf("unknown approval phase %q; use plan or implementation", phase)
	}
	if err := state.Save(root, value); err != nil {
		return err
	}
	if command.OptBool("json") {
		raw, err := json.MarshalIndent(map[string]any{"slug": slug, "phase": phase, "approval": approval}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, string(raw))
		return nil
	}
	fmt.Fprintf(os.Stdout, "%s approved %s for %s.\n", green("OK"), phase, bold(slug))
	return nil
}

func runGuard(command *cmdr.Command) error {
	root := stateTargetDir(command)
	slug, err := stateSlug(command, root)
	if err != nil {
		return err
	}
	value, err := state.Load(root, slug)
	if err != nil {
		return err
	}
	if !command.OptBool("pre-approval") {
		return fmt.Errorf("guard requires --pre-approval")
	}
	if value.Phase != state.PhasePlanning && value.Phase != state.PhaseGrooming {
		if command.OptBool("json") {
			raw, _ := json.MarshalIndent(map[string]any{"ok": true, "reason": "not planning"}, "", "  ")
			fmt.Fprintln(os.Stdout, string(raw))
			return nil
		}
		fmt.Fprintln(os.Stdout, yellow("Guard: not in planning; no pre-approval check needed."))
		return nil
	}
	planned, err := plannedFiles(root, slug, value)
	if err != nil {
		return err
	}
	changed, err := guardChanges(root, planned)
	if err != nil {
		return err
	}
	if len(changed) > 0 {
		if command.OptBool("json") {
			raw, _ := json.MarshalIndent(map[string]any{"ok": false, "changed": changed}, "", "  ")
			fmt.Fprintln(os.Stdout, string(raw))
		} else {
			fmt.Fprintln(os.Stdout, red("Guard failed: implementation files changed before approval:"))
			for _, path := range changed {
				fmt.Fprintf(os.Stdout, "  - %s\n", path)
			}
		}
		setExitCode(1)
		return nil
	}
	if command.OptBool("json") {
		raw, _ := json.MarshalIndent(map[string]any{"ok": true, "changed": []string{}}, "", "  ")
		fmt.Fprintln(os.Stdout, string(raw))
		return nil
	}
	fmt.Fprintln(os.Stdout, green("Guard passed: only planning artifacts changed."))
	return nil
}

func runAbandon(command *cmdr.Command) error {
	root := stateTargetDir(command)
	slug, err := stateSlug(command, root)
	if err != nil {
		return err
	}
	value, err := state.Load(root, slug)
	if err != nil {
		return err
	}
	archive, err := archiveChange(root, slug)
	if err != nil {
		return err
	}
	value.Phase = state.PhaseAbandoned
	if err := state.Save(root, value); err != nil {
		return err
	}
	if command.OptBool("json") {
		raw, _ := json.MarshalIndent(map[string]any{"slug": slug, "phase": value.Phase}, "", "  ")
		fmt.Fprintln(os.Stdout, string(raw))
		return nil
	}
	fmt.Fprintf(os.Stdout, "%s marked %s abandoned; snapshot: %s\n", yellow("Abandoned"), bold(slug), archive)
	return nil
}

func stateTargetDir(command *cmdr.Command) string {
	if value := command.OptString("target-dir"); value != "" {
		return value
	}
	return config.Default().WorkDir
}

func stateSlug(command *cmdr.Command, root string) (string, error) {
	if slug := strings.TrimSpace(command.Arg(0)); slug != "" {
		return slug, nil
	}
	slugs, err := state.ActiveSlugs(root)
	if err != nil {
		return "", err
	}
	switch len(slugs) {
	case 0:
		return "", fmt.Errorf("no active SDS change found under .specs/changes")
	case 1:
		return slugs[0], nil
	default:
		return "", fmt.Errorf("multiple active SDS changes: %s; pass a slug", strings.Join(slugs, ", "))
	}
}

func nextAction(root string, value state.State) string {
	switch value.Phase {
	case state.PhaseGrooming:
		return "Resolve material questions with the user, then write the plan."
	case state.PhasePlanning:
		return "Write or revise the plan, run sds validate --strict, then ask for plan approval."
	case state.PhaseApproved:
		if !state.ApprovalMatches(root, value) {
			return "The plan changed after approval; re-validate and ask for approval again."
		}
		return "Implement the approved tasks, recording evidence as each task passes."
	case state.PhaseImplementing:
		return "Continue pending tasks; run sds verify and record evidence."
	case state.PhaseReview:
		return "Run the read-only review, then ask for final approval."
	case state.PhaseDone:
		return "No action: the change is complete."
	case state.PhaseBlocked:
		return "Resolve the blocker, then resume the change."
	case state.PhaseAbandoned:
		return "No action: the change was abandoned."
	default:
		return "Inspect the artifacts and decide the next step."
	}
}

func implementationChanges(root string) ([]string, error) {
	command := exec.Command("git", "-C", root, "status", "--porcelain", "--untracked-files=all")
	raw, err := command.Output()
	if err != nil {
		// A directory that is not a git repository cannot be checked. The
		// guard is advisory there, not a blocker.
		return nil, nil
	}
	var changed []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if len(line) < 3 {
			continue
		}
		path := strings.TrimSpace(line[3:])
		if path == "" {
			continue
		}
		normalized := filepath.ToSlash(path)
		if strings.HasPrefix(normalized, ".specs/") || strings.HasPrefix(normalized, ".sds/") {
			continue
		}
		changed = append(changed, normalized)
	}
	return changed, nil
}

func archiveChange(root, slug string) (string, error) {
	source := state.ChangeDir(root, slug)
	destination := filepath.Join(root, ".specs", "changes", ".archive", slug+"-"+time.Now().UTC().Format("20060102T150405Z"))
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(source, entry.Name()))
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(destination, entry.Name()), raw, 0o644); err != nil {
			return "", err
		}
	}
	return destination, nil
}
