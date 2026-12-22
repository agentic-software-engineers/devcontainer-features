package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// sharedScripts writes the shared scripts into the root's lib folder.
func sharedScripts(t *testing.T, root string) {
	t.Helper()
	writeFile(t, root, "lib/lib.sh", "# library\n")
	writeFile(t, root, "lib/hook.sh", "# hook\n")
	writeFile(t, root, "lib/state-dir.sh", "# state dir\n")
}

// Each shared script pairs with the features that source or ship it.
func TestCopiesPairsEachSharedScript(t *testing.T) {
	root := t.TempDir()
	sharedScripts(t, root)
	writeFile(t, root, "src/tool/install.sh", ". \"$(dirname \"$0\")/lib.sh\"\n")
	writeFile(t, root, "src/tool/init.sh", ". \"$(dirname \"$0\")/hook.sh\"\n")
	writeFile(t, root, "src/tool/state-dir.sh", "")
	writeFile(t, root, "src/tool/devcontainer-feature.json", `{ "id": "tool" }`)
	writeFile(t, root, "src/plain/install.sh", "echo plain\n")
	writeFile(t, root, "src/plain/devcontainer-feature.json", `{ "id": "plain" }`)

	copies, problems := Copies(load(t, root))

	want := []Copy{
		{"lib/lib.sh", "src/tool/lib.sh"},
		{"lib/hook.sh", "src/tool/hook.sh"},
		{"lib/state-dir.sh", "src/tool/state-dir.sh"},
	}
	// Report a result that differs from the expected one
	if !slices.Equal(copies, want) {
		t.Errorf("copies = %v\nwant %v", copies, want)
	}
	expect(t, problems)
}

// A library copy or a hook copy its feature leaves unsourced is named.
func TestCopiesNamesAnUnsourcedCopy(t *testing.T) {
	root := t.TempDir()
	sharedScripts(t, root)
	writeFile(t, root, "src/plain/install.sh", "echo plain\n")
	writeFile(t, root, "src/plain/init.sh", "#!/bin/sh\n")
	writeFile(t, root, "src/plain/lib.sh", "# library\n")
	writeFile(t, root, "src/plain/hook.sh", "# hook\n")
	writeFile(t, root, "src/plain/devcontainer-feature.json", `{ "id": "plain" }`)

	copies, problems := Copies(load(t, root))

	// Report a result that differs from the expected one
	if len(copies) != 0 {
		t.Errorf("copies = %v, want none", copies)
	}
	expect(t, problems,
		"src/plain/lib.sh: source it from install.sh or remove this copy",
		"src/plain/hook.sh: source it from init.sh or remove this copy")
}

// A copy that differs from its source is named, and the sync brings it back.
func TestDriftNamesACopyTheSyncMatches(t *testing.T) {
	root := t.TempDir()
	sharedScripts(t, root)
	writeFile(t, root, "src/tool/lib.sh", "# an earlier library\n")
	copies := []Copy{{"lib/lib.sh", "src/tool/lib.sh"}}

	before := Drift(root, copies)
	err := SyncCopies(root, copies)
	after := Drift(root, copies)

	expect(t, before, "src/tool/lib.sh: run `go run ./cmd/features sync` to match lib/lib.sh")
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, after)
	// Report a result that differs from the expected one
	if data, _ := os.ReadFile(filepath.Join(root, "src/tool/lib.sh")); string(data) != "# library\n" {
		t.Errorf("copy = %q, want the library", data)
	}
}

// Every copy in the repository matches its source.
func TestDriftAcceptsTheRepository(t *testing.T) {
	root := filepath.Join("..", "..")
	copies, problems := Copies(load(t, root))

	problems = append(problems, Drift(root, copies)...)

	expect(t, problems)
}
