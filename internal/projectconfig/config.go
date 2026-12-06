// Package projectconfig reads the optional repository configuration that
// makes verification commands and protected paths explicit. It is an
// override: when the file is absent, the validator infers the common cases.
package projectconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// FileName is the optional configuration file inside .sds.
const FileName = ".sds/config.json"

// Verify holds the commands the project uses for fast and full verification.
type Verify struct {
	Fast string `json:"fast,omitempty"`
	Full string `json:"full,omitempty"`
}

// Config is the repository configuration.
type Config struct {
	ArtifactRoot   string            `json:"artifactRoot,omitempty"`
	Verify         Verify            `json:"verify,omitempty"`
	ProtectedPaths []string          `json:"protectedPaths,omitempty"`
	LaneRules      map[string]string `json:"laneRules,omitempty"`
}

// Load reads the configuration of a project. A missing or malformed file
// yields the zero value: configuration is optional.
func Load(root string) Config {
	raw, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		return Config{}
	}
	var value Config
	if err := json.Unmarshal(raw, &value); err != nil {
		return Config{}
	}
	return value
}

// Fast returns the configured fast verification command, if any.
func (c Config) Fast() string { return c.Verify.Fast }

// Full returns the configured full verification command, if any.
func (c Config) Full() string { return c.Verify.Full }
