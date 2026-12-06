package projectconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	root := t.TempDir()
	if value := Load(root); value.Fast() != "" {
		t.Fatal("a missing config should be empty")
	}
	if err := os.MkdirAll(filepath.Join(root, ".sds"), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{"verify":{"fast":"go test ./...","full":"go test ./..."},"protectedPaths":["auth/"]}`
	if err := os.WriteFile(filepath.Join(root, FileName), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	value := Load(root)
	if value.Fast() != "go test ./..." || value.Full() != "go test ./..." {
		t.Fatalf("unexpected config: %+v", value)
	}
	if len(value.ProtectedPaths) != 1 {
		t.Fatalf("unexpected protected paths: %v", value.ProtectedPaths)
	}
}
