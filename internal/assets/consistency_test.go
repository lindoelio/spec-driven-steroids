package assets

import (
	"io/fs"
	"strings"
	"testing"
)

// TestCanonicalPromptsUseOneVocabulary guards the workflow vocabulary against
// drift. A second spelling is a second contract.
func TestCanonicalPromptsUseOneVocabulary(t *testing.T) {
	forbidden := []string{
		"PASS WITH NOTES",
		"APPROVE WITH NOTES",
		"REQUEST CHANGES",
		"Approval with Notes",
		"## Open Questions",
	}
	err := fs.WalkDir(CanonicalFS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		raw, err := fs.ReadFile(CanonicalFS(), path)
		if err != nil {
			return err
		}
		content := string(raw)
		for _, value := range forbidden {
			if strings.Contains(content, value) {
				t.Errorf("%s still contains %q", path, value)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
