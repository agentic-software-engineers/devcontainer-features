package check

import (
	"path/filepath"
	"testing"

	"github.com/agentic-software-engineers/devcontainer-features/internal/fixture"
)

// renovateConfig writes a Renovate configuration with one manager that reads a version from the pin
// files of a tool's test.
func renovateConfig(t *testing.T, root string) {
	t.Helper()
	writeFile(t, root, ".github/renovate.json", `{
	  "customManagers": [ {
	    "customType": "regex",
	    "description": "Keep the pinned tool release in its test on the newest release.",
	    "managerFilePatterns": [ "/^test/tool/scenarios\\.json$/", "/^test/tool/pinned_version\\.sh$/" ],
	    "matchStrings": [ "\"version\": \"(?<currentValue>\\d+\\.\\d+\\.\\d+)\"", "TOOL=\"(?<currentValue>\\d+\\.\\d+\\.\\d+)\"" ],
	    "datasourceTemplate": "github-releases",
	    "depNameTemplate": "`+fixture.Owner+`/tool" } ] }`)
}

// Pin files that each hold a line the manager reads pass.
func TestRenovateAcceptsReachedPins(t *testing.T) {
	root := t.TempDir()
	renovateConfig(t, root)
	writeFile(t, root, "test/tool/scenarios.json", `{ "pinned_version": { "features": { "tool": { "version": "1.2.3" } } } }`)
	writeFile(t, root, "test/tool/pinned_version.sh", "TOOL=\"1.2.3\"\ncheck \"tool pinned to $TOOL\" tool --version\n")

	problems, err := Renovate(root)

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// A file whose pin sits outside every match string is named.
func TestRenovateNamesAPinTheManagerMisses(t *testing.T) {
	root := t.TempDir()
	renovateConfig(t, root)
	writeFile(t, root, "test/tool/scenarios.json", `{ "pinned_version": { "features": { "tool": { "version": "1.2.3" } } } }`)
	writeFile(t, root, "test/tool/pinned_version.sh", "check \"tool pinned to 1.2.3\" tool --version\n")

	problems, err := Renovate(root)

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, "test/tool/pinned_version.sh: needs a line the matchStrings of "+fixture.Owner+"/tool read, so Renovate updates its pin")
}

// Each file pattern needs a file to match.
func TestRenovateNamesAPatternWithoutAFile(t *testing.T) {
	root := t.TempDir()
	renovateConfig(t, root)
	writeFile(t, root, "test/tool/scenarios.json", `{ "pinned_version": { "features": { "tool": { "version": "1.2.3" } } } }`)

	problems, err := Renovate(root)

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, ".github/renovate.json: customManagers[0] ("+fixture.Owner+"/tool): managerFilePatterns[1] needs a file to match")
}

// A file pattern outside the /regex/ form is named.
func TestRenovateReadsPatternsAsRegularExpressions(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".github/renovate.json", `{ "customManagers": [ {
	  "managerFilePatterns": [ "test/**/scenarios.json" ], "matchStrings": [ "x" ], "depNameTemplate": "`+fixture.Owner+`/tool" } ] }`)

	problems, err := Renovate(root)

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, ".github/renovate.json: customManagers[0] ("+fixture.Owner+"/tool): managerFilePatterns[0] needs the /regex/ form")
}

// Every manager of the repository reaches each file it names.
func TestRenovateAcceptsTheRepository(t *testing.T) {
	problems, err := Renovate(filepath.Join("..", ".."))

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}
