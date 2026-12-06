// Package prompts identifies the canonical prompt generation the binary ships.
package prompts

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"sort"
	"strings"

	"github.com/lindoelio/spec-driven-steroids/internal/assets"
)

// Version is the prompt generation version. Bump it when the canonical
// prompt tree changes in a way a host should notice.
const Version = "2.0.0"

// Checksum returns the deterministic SHA-256 of the canonical prompt tree.
// Paths and contents are both hashed, in sorted order, so a rename or a
// content edit changes the digest.
func Checksum() (string, error) {
	tree := assets.CanonicalFS()
	paths := make([]string, 0, 128)
	if err := fs.WalkDir(tree, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		paths = append(paths, strings.TrimPrefix(path, "./"))
		return nil
	}); err != nil {
		return "", err
	}
	sort.Strings(paths)
	hash := sha256.New()
	for _, path := range paths {
		raw, err := fs.ReadFile(tree, path)
		if err != nil {
			return "", err
		}
		hash.Write([]byte(path))
		hash.Write([]byte{0})
		hash.Write(raw)
		hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
