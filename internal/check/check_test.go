package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// writeFile writes a file below the root, with the folders it needs.
func writeFile(t *testing.T, root, name, text string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// load reads the features below the root.
func load(t *testing.T, root string) []feature.Feature {
	t.Helper()
	features, err := feature.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return features
}

// expect compares the problems a check names with the expected lines, in order.
func expect(t *testing.T, problems []string, want ...string) {
	t.Helper()
	if !slices.Equal(problems, want) {
		t.Errorf("problems = %q\nwant %q", problems, want)
	}
}
