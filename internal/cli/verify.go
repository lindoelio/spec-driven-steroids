package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lindoelio/spec-driven-steroids/internal/cmdr"
	"github.com/lindoelio/spec-driven-steroids/internal/projectconfig"
	"github.com/lindoelio/spec-driven-steroids/internal/state"
)

var verifyTaskPattern = regexp.MustCompile(`^- \[[^\]]\]\s+` + "`?" + `([0-9]+\.[0-9]+|[0-9]+)\.?` + "`?" + `\s+`)
var verifyCommandPattern = regexp.MustCompile("`([^`]+)`")

// verifyPayload is the machine-readable result of sds verify.
type verifyPayload struct {
	Slug     string `json:"slug"`
	Task     string `json:"task"`
	Command  string `json:"command"`
	Passed   bool   `json:"passed"`
	ExitCode int    `json:"exitCode"`
	Output   string `json:"output,omitempty"`
	Error    string `json:"error,omitempty"`
}

// NewVerifyCommand builds the verification command.
func NewVerifyCommand() *cmdr.Command {
	cmd := cmdr.New("verify")
	cmd.Description("Run the configured fast or full verification, or one task's Verify command")
	cmd.Argument("[slug]", "Change slug")
	cmd.Option("--fast", "Run the configured fast verification")
	cmd.Option("--full", "Run the configured full verification")
	cmd.Option("--task <id>", "Run the Verify command of one task")
	cmd.OptionWithDefault("--target-dir <path>", "Project root directory", "")
	cmd.Option("--json", "Emit a JSON summary")
	cmd.Action(func(command *cmdr.Command, args []string) error {
		return runVerify(command)
	})
	return cmd
}

func runVerify(command *cmdr.Command) error {
	root := stateTargetDir(command)
	slug, err := stateSlug(command, root)
	if err != nil {
		return err
	}
	value, err := state.Load(root, slug)
	if err != nil {
		return err
	}

	taskID := strings.TrimSpace(command.OptString("task"))
	commandText := ""
	if taskID != "" {
		commandText, err = taskVerifyCommand(root, slug, value, taskID)
		if err != nil {
			return err
		}
	} else {
		configValue := projectconfig.Load(root)
		if command.OptBool("full") {
			commandText = configValue.Full()
		} else {
			commandText = configValue.Fast()
		}
		if commandText == "" {
			commandText = inferVerification(root)
		}
	}
	if commandText == "" {
		return fmt.Errorf("no verification command configured; add .sds/config.json or pass --task")
	}

	args := shellArgsForCurrentOS(commandText)
	process := exec.Command(args[0], args[1:]...)
	process.Dir = root

	asJSON := command.OptBool("json")
	var output bytes.Buffer
	if asJSON {
		process.Stdout = &output
		process.Stderr = &output
	} else {
		fmt.Fprintf(os.Stdout, "%s %s\n", bold("Verify:"), commandText)
		process.Stdout = os.Stdout
		process.Stderr = os.Stderr
	}

	runErr := process.Run()
	passed := runErr == nil
	exitCode := exitCodeOf(runErr)

	if asJSON {
		payload := verifyPayload{
			Slug:     slug,
			Task:     taskID,
			Command:  commandText,
			Passed:   passed,
			ExitCode: exitCode,
			Output:   output.String(),
		}
		if runErr != nil {
			payload.Error = runErr.Error()
		}
		raw, marshalErr := json.MarshalIndent(payload, "", "  ")
		if marshalErr != nil {
			return marshalErr
		}
		fmt.Fprintln(os.Stdout, string(raw))
	} else if runErr != nil {
		fmt.Fprintln(os.Stderr, red(runErr.Error()))
	}

	if !passed {
		setExitCode(1)
	}
	return nil
}

func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode()
	}
	return 1
}

func taskVerifyCommand(root, slug string, value state.State, taskID string) (string, error) {
	path := filepath.Join(root, ".specs", "changes", slug, "tasks.md")
	if value.Lane == state.LaneBrief {
		path = filepath.Join(root, ".specs", "changes", slug, "brief.md")
	} else if _, err := os.Stat(path); err != nil {
		brief := filepath.Join(root, ".specs", "changes", slug, "brief.md")
		if _, briefErr := os.Stat(brief); briefErr == nil {
			path = brief
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(raw), "\n")
	inTask := false
	for _, line := range lines {
		if match := verifyTaskPattern.FindStringSubmatch(line); match != nil {
			inTask = match[1] == taskID
			if inTask {
				if command := verifyCommandPattern.FindStringSubmatch(line); command != nil {
					return command[1], nil
				}
			}
			continue
		}
		if !inTask {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "- [") || strings.HasPrefix(strings.TrimSpace(line), "## ") {
			inTask = false
			continue
		}
		if strings.Contains(line, "Verify:") {
			if command := verifyCommandPattern.FindStringSubmatch(line); command != nil {
				return command[1], nil
			}
		}
	}
	return "", fmt.Errorf("task %s has no backticked Verify command", taskID)
}

func inferVerification(root string) string {
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
		return "go test ./..."
	}
	if _, err := os.Stat(filepath.Join(root, "package.json")); err == nil {
		return "pnpm test"
	}
	if _, err := os.Stat(filepath.Join(root, "Makefile")); err == nil {
		return "make test"
	}
	return ""
}
