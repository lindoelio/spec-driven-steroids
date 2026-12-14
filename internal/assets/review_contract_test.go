package assets

import (
	"strings"
	"testing"
)

// TestTheReviewChecklistsDoNotForceFindings guards the bounded Red Team
// contract: the artifact checklists must not impose a minimum finding quota
// and must allow a clean result.
func TestTheReviewChecklistsDoNotForceFindings(t *testing.T) {
	for _, name := range []string{"requirements", "design", "tasks"} {
		content := read(t, "skills/sds-reviewer/artifacts/"+name+".md")
		if strings.Contains(content, "must find at least 3") {
			t.Errorf("%s checklist still requires a minimum number of weaknesses", name)
		}
		if !strings.Contains(content, "zero findings is a valid result") {
			t.Errorf("%s checklist does not allow a clean zero-finding result", name)
		}
	}
}

// TestRedTeamReviewIsBounded guards the two-round review contract and the
// ESCALATE user decision on a second FAIL.
func TestRedTeamReviewIsBounded(t *testing.T) {
	content := read(t, "skills/sds-planner/references/full-lane-phases.md")
	if strings.Contains(content, "Fix and re-run Red Team Review") {
		t.Error("the full-lane reference still contains the unbounded Red Team retry rule")
	}
	for _, phrase := range []string{
		"capped at **two review rounds**",
		"Round 2 — focused re-review",
		"Set the Red Team gate outcome to `ESCALATE` and stop",
		"never launch a third round automatically",
		"Fix specific findings",
		"Approve with documented risk",
		"Slice scope",
	} {
		if !strings.Contains(content, phrase) {
			t.Errorf("full-lane reference is missing %q", phrase)
		}
	}
}

// TestFindingSeverityRequiresDeterministicEvidence guards the calibrated
// blocking definition.
func TestFindingSeverityRequiresDeterministicEvidence(t *testing.T) {
	content := read(t, "skills/sds-reviewer/references/finding-severity.md")
	for _, phrase := range []string{
		"deterministic defect",
		"design preference",
		"A clean review with zero findings is valid",
	} {
		if !strings.Contains(content, phrase) {
			t.Errorf("finding severity reference is missing %q", phrase)
		}
	}
}

// TestTheReviewerSkillRejectsForcedFindingsAndScopesReReview guards the
// reviewer-side half of the contract.
func TestTheReviewerSkillRejectsForcedFindingsAndScopesReReview(t *testing.T) {
	content := read(t, "skills/sds-reviewer/SKILL.md")
	for _, phrase := range []string{
		"No forced findings",
		"focused re-review",
		"Do not run a new full audit",
	} {
		if !strings.Contains(content, phrase) {
			t.Errorf("reviewer skill is missing %q", phrase)
		}
	}
}
