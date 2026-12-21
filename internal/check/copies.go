package check

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// Copy pairs a shared script with a feature's copy of it, both relative to the repository root.
type Copy struct {
	Source string
	Target string
}

// shared names each shared script, the feature script that sources it, and whether a feature takes
// it by shipping a copy alone.
var shared = []struct {
	script  string
	sourcer string
	shipped bool
}{
	{"lib.sh", "install.sh", false},
	{"hook.sh", "init.sh", false},
	{"state-dir.sh", "", true},
}

// Copies pairs each shared script with the features that carry it: the library with every feature
// whose install script sources it, the hook with every feature whose own hook sources it, and the
// state-dir guard with every feature that ships one. It also names each copy its feature leaves
// unsourced.
func Copies(features []feature.Feature) ([]Copy, []string) {
	var copies []Copy
	var problems []string
	// Read which shared scripts each feature carries
	for _, f := range features {
		// Pair each shared script with the feature that sources or ships it
		for _, s := range shared {
			target := filepath.Join("src", f.Name, s.script)
			// Take a shipped script, or one the feature's script sources
			if s.shipped && f.Ships(s.script) || !s.shipped && f.Sources(s.sourcer, s.script) {
				copies = append(copies, Copy{Source: filepath.Join("lib", s.script), Target: target})
				continue
			}
			// Name a copy whose feature leaves it unsourced
			if f.Ships(s.script) {
				problems = append(problems, target+": source it from "+s.sourcer+" or remove this copy")
			}
		}
	}
	return copies, problems
}

// Drift names each copy that differs from its source.
func Drift(root string, copies []Copy) []string {
	var problems []string
	// Compare each copy with its source
	for _, c := range copies {
		source, err := os.ReadFile(filepath.Join(root, c.Source))
		// Name the source the copy needs
		if err != nil {
			problems = append(problems, c.Source+": needs to be readable for "+c.Target)
			continue
		}
		target, err := os.ReadFile(filepath.Join(root, c.Target))
		// Name a copy that differs from its source
		if err != nil || !bytes.Equal(source, target) {
			problems = append(problems, c.Target+": run `go run ./cmd/features sync` to match "+c.Source)
		}
	}
	return problems
}

// SyncCopies writes each source over its copy.
func SyncCopies(root string, copies []Copy) error {
	// Write each copy from its source
	for _, c := range copies {
		data, err := os.ReadFile(filepath.Join(root, c.Source))
		// Hand back a source that fails to read
		if err != nil {
			return err
		}
		// Hand back a copy that fails to write
		if err := os.WriteFile(filepath.Join(root, c.Target), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
