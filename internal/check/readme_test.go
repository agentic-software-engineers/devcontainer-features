package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/agentic-software-engineers/devcontainer-features/internal/fixture"
)

// described writes a feature's metadata with its description and icon field, and its README row
// with its description and Icon cell.
func described(t *testing.T, root, name, description, line, cell, icon string) {
	t.Helper()
	metadata := `{ "id": "` + name + `", "description": "` + description + `"`
	// Add the icon field when the feature names one
	if icon != "" {
		metadata += `, "customizations": { "ase": { "icon": "` + icon + `" } }`
	}
	writeFile(t, root, "src/"+name+"/devcontainer-feature.json", metadata+" }")
	writeFile(t, root, "README.md",
		"| "+cell+" | **"+name+"** | "+line+" | `ghcr.io/agentic-software-engineers/devcontainer-features/"+name+"` |\n")
}

// A description equal to its README line passes.
func TestReadmeAcceptsAnEqualDescription(t *testing.T) {
	root := t.TempDir()
	described(t, root, "tool", "A tool for examples.", "A tool for examples.", "", "")

	problems := Readme(root, load(t, root))

	expect(t, problems)
}

// A description that differs from its README line is named.
func TestReadmeNamesADifferentDescription(t *testing.T) {
	root := t.TempDir()
	described(t, root, "tool", "A tool.", "A tool for examples.", "", "")

	problems := Readme(root, load(t, root))

	expect(t, problems, "src/tool: the description differs from its README line")
}

// A simple-icons mark 40 px wide in the Icon cell, the one the icon field names, passes.
func TestReadmeAcceptsTheNamedMark(t *testing.T) {
	root := t.TempDir()
	described(t, root, "tool", "A tool for examples.", "A tool for examples.",
		`<img src="https://cdn.simpleicons.org/`+fixture.Icon+`/_/white" alt="" width="40">`, fixture.Icon)

	problems := Readme(root, load(t, root))

	expect(t, problems)
}

// Any other image in the Icon cell is named.
func TestReadmeNamesAnotherImage(t *testing.T) {
	root := t.TempDir()
	described(t, root, "tool", "A tool for examples.", "A tool for examples.",
		`<img src="https://`+fixture.Host+`/tool.svg" alt="" width="40">`, "")

	problems := Readme(root, load(t, root))

	expect(t, problems, "src/tool: the Icon cell is empty or one 40 px simple-icons mark")
}

// A mark other than the one the icon field names is named.
func TestReadmeNamesAnotherMark(t *testing.T) {
	root := t.TempDir()
	described(t, root, "tool", "A tool for examples.", "A tool for examples.",
		`<img src="https://cdn.simpleicons.org/`+fixture.Icon+`" alt="" width="40">`, "other")

	problems := Readme(root, load(t, root))

	expect(t, problems, "src/tool: the Icon cell differs from customizations.ase.icon")
}

// A feature the README leaves out is named.
func TestReadmeAsksForARow(t *testing.T) {
	root := t.TempDir()
	described(t, root, "tool", "A tool.", "A tool.", "", "")
	// Stop the test when its setup fails
	if err := os.WriteFile(filepath.Join(root, "README.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	problems := Readme(root, load(t, root))

	expect(t, problems, "src/tool: needs a README row")
}

// Every feature of the repository matches its README row.
func TestReadmeAcceptsTheRepository(t *testing.T) {
	root := filepath.Join("..", "..")

	problems := Readme(root, load(t, root))

	expect(t, problems)
}
