// Package state records the small amount of workflow state that cannot be
// derived from the artifacts: the lane, the current phase and the human
// approvals. Everything else is read from .specs/changes/<slug>.
package state

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lindoelio/spec-driven-steroids/internal/prompts"
)

// SchemaVersion is the state format version.
const SchemaVersion = 1

// FileName is the hidden state file inside a change directory.
const FileName = ".state.json"

// PromptVersion is the canonical prompt generation this state follows.
const PromptVersion = prompts.Version

// Lane identifies the planning lane.
type Lane string

const (
	// LaneBrief is the compact lane.
	LaneBrief Lane = "brief"
	// LaneFull is the requirements/design/tasks lane.
	LaneFull Lane = "full"
)

// Phase identifies the current workflow phase.
type Phase string

const (
	// PhaseGrooming means material questions are still being resolved.
	PhaseGrooming Phase = "grooming"
	// PhasePlanning means the planning artifact is being written.
	PhasePlanning Phase = "planning"
	// PhaseApproved means the plan is approved and implementation may start.
	PhaseApproved Phase = "approved"
	// PhaseImplementing means tasks are being executed.
	PhaseImplementing Phase = "implementing"
	// PhaseReview means implementation is complete and review is next.
	PhaseReview Phase = "review"
	// PhaseDone means the change is complete.
	PhaseDone Phase = "done"
	// PhaseBlocked means the change cannot proceed without a decision.
	PhaseBlocked Phase = "blocked"
	// PhaseAbandoned means the change was deliberately stopped.
	PhaseAbandoned Phase = "abandoned"
)

// Approval is one recorded human approval.
type Approval struct {
	At   string `json:"at"`
	By   string `json:"by"`
	Hash string `json:"hash"`
}

// State is the persisted workflow state.
type State struct {
	Schema        int                 `json:"schema"`
	PromptVersion string              `json:"promptVersion,omitempty"`
	Slug          string              `json:"slug"`
	Lane          Lane                `json:"lane"`
	Phase         Phase               `json:"phase"`
	Strict        bool                `json:"strict"`
	Approvals     map[string]Approval `json:"approvals,omitempty"`
	Blocked       string              `json:"blocked,omitempty"`
}

// ChangeDir returns the change directory for a slug.
func ChangeDir(projectRoot, slug string) string {
	return filepath.Join(projectRoot, ".specs", "changes", slug)
}

// Path returns the state file path for a slug.
func Path(projectRoot, slug string) string {
	return filepath.Join(ChangeDir(projectRoot, slug), FileName)
}

// Load reads the state of a change. When the state file does not exist, it
// infers a state from the artifacts so that an existing spec keeps working.
func Load(projectRoot, slug string) (State, error) {
	raw, err := os.ReadFile(Path(projectRoot, slug))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Infer(projectRoot, slug), nil
		}
		return State{}, err
	}
	var value State
	if err := json.Unmarshal(raw, &value); err != nil {
		return State{}, err
	}
	if value.Schema == 0 {
		value.Schema = SchemaVersion
	}
	if value.Slug == "" {
		value.Slug = slug
	}
	if value.Phase == "" {
		value.Phase = PhasePlanning
	}
	if value.Approvals == nil {
		value.Approvals = map[string]Approval{}
	}
	return value, nil
}

// Save writes the state atomically.
func Save(projectRoot string, value State) error {
	if value.Schema == 0 {
		value.Schema = SchemaVersion
	}
	if value.PromptVersion == "" {
		value.PromptVersion = PromptVersion
	}
	if value.Approvals == nil {
		value.Approvals = map[string]Approval{}
	}
	dir := ChangeDir(projectRoot, value.Slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(dir, ".state-*.json")
	if err != nil {
		return err
	}
	name := temporary.Name()
	defer os.Remove(name)
	if _, err := temporary.Write(append(raw, '\n')); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(name, Path(projectRoot, value.Slug))
}

// Infer builds a state from the artifacts present in the change directory.
func Infer(projectRoot, slug string) State {
	value := State{
		Schema:        SchemaVersion,
		PromptVersion: PromptVersion,
		Slug:          slug,
		Lane:          LaneFull,
		Phase:         PhasePlanning,
		Strict:        true,
		Approvals:     map[string]Approval{},
	}
	dir := ChangeDir(projectRoot, slug)
	if fileExists(filepath.Join(dir, "brief.md")) {
		value.Lane = LaneBrief
	}
	if !fileExists(filepath.Join(dir, "brief.md")) &&
		!fileExists(filepath.Join(dir, "requirements.md")) &&
		!fileExists(filepath.Join(dir, "design.md")) &&
		!fileExists(filepath.Join(dir, "tasks.md")) {
		value.Phase = PhaseGrooming
	}
	return value
}

// ActiveSlugs returns the change slugs that have artifacts or state, sorted.
func ActiveSlugs(projectRoot string) ([]string, error) {
	root := filepath.Join(projectRoot, ".specs", "changes")
	entries, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var slugs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		if fileExists(filepath.Join(dir, "brief.md")) ||
			fileExists(filepath.Join(dir, "requirements.md")) ||
			fileExists(filepath.Join(dir, "design.md")) ||
			fileExists(filepath.Join(dir, "tasks.md")) ||
			fileExists(filepath.Join(dir, FileName)) {
			slugs = append(slugs, entry.Name())
		}
	}
	sort.Strings(slugs)
	return slugs, nil
}

// PlanHash returns the normalized hash of the planning artifacts. Task status
// markers and evidence lines are excluded so that progress does not invalidate
// an approval.
func PlanHash(projectRoot string, value State) (string, error) {
	dir := ChangeDir(projectRoot, value.Slug)
	var files []string
	if value.Lane == LaneBrief {
		files = []string{"brief.md"}
	} else {
		files = []string{"requirements.md", "design.md", "tasks.md"}
	}
	hash := sha256.New()
	for _, name := range files {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", err
		}
		hash.Write([]byte(name))
		hash.Write([]byte{0})
		hash.Write([]byte(normalizePlan(string(raw))))
		hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// ApprovalMatches reports whether the recorded plan approval matches the
// current artifacts.
func ApprovalMatches(projectRoot string, value State) bool {
	approval, ok := value.Approvals["plan"]
	if !ok || approval.Hash == "" {
		return false
	}
	current, err := PlanHash(projectRoot, value)
	return err == nil && current == approval.Hash
}

func normalizePlan(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	lines := strings.Split(content, "\n")
	normalized := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "evidence:") || strings.HasPrefix(lower, "- evidence:") {
			continue
		}
		line = normalizeStatus(line)
		normalized = append(normalized, strings.TrimRight(line, " 	"))
	}
	return strings.Join(normalized, "\n")
}

func normalizeStatus(line string) string {
	trimmed := strings.TrimLeft(line, " 	")
	if !strings.HasPrefix(trimmed, "- [") {
		return line
	}
	rest := trimmed[3:]
	if len(rest) < 2 || rest[1] != ']' {
		return line
	}
	return strings.Repeat(" ", len(line)-len(trimmed)) + "- [ ]" + rest[2:]
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
