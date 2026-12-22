package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/agentic-software-engineers/devcontainer-features/internal/fixture"
)

// aptHosts writes the library's apt hosts and one feature that sources the library, with the given
// build list.
func aptHosts(t *testing.T, root, build string) {
	t.Helper()
	writeFile(t, root, "lib/apt-hosts.json", `[
	  { "name": "`+fixture.AptHost+`", "ports": [80], "description": "Packages apt installs" } ]`)
	writeFile(t, root, "src/tool/install.sh", ". \"$(dirname \"$0\")/lib.sh\"\n")
	writeFile(t, root, "src/tool/devcontainer-feature.json",
		`{ "id": "tool", "customizations": { "o3s": { "build": `+build+`, "run": [] } } }`)
}

// The sync keeps the feature's own hosts, takes each apt host as the library declares it, and sorts
// the list by name.
func TestSyncAptHostsMergesTheBuildList(t *testing.T) {
	root := t.TempDir()
	aptHosts(t, root, `[
	  { "name": "`+fixture.LastHost+`", "ports": [443], "description": "Release downloads" },
	  { "name": "`+fixture.AptHost+`", "ports": [8080], "description": "An earlier apt host" } ]`)
	hosts, err := ReadAptHosts(root)
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}

	err = SyncAptHosts(load(t, root), hosts)

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "src/tool/devcontainer-feature.json"))
	want := `{
  "id": "tool",
  "customizations": {
    "o3s": {
      "build": [
        {
          "name": "` + fixture.AptHost + `",
          "ports": [
            80
          ],
          "description": "Packages apt installs"
        },
        {
          "name": "` + fixture.LastHost + `",
          "ports": [
            443
          ],
          "description": "Release downloads"
        }
      ],
      "run": []
    }
  }
}
`
	// Report a result that differs from the expected one
	if string(data) != want {
		t.Errorf("metadata = %s\nwant %s", data, want)
	}
}

// A build list short of the apt hosts is named, and passes once synced.
func TestAptHostsNamesABuildListTheSyncCompletes(t *testing.T) {
	root := t.TempDir()
	aptHosts(t, root, `[]`)
	hosts, err := ReadAptHosts(root)
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}

	before, _ := AptHosts(load(t, root), hosts)
	err = SyncAptHosts(load(t, root), hosts)
	after, _ := AptHosts(load(t, root), hosts)

	expect(t, before, "src/tool/devcontainer-feature.json: run `go run ./cmd/features sync` to add the apt hosts to its build list")
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, after)
}

// A feature that leaves the library aside keeps its build list as it is.
func TestAptHostsLeavesOtherFeatures(t *testing.T) {
	root := t.TempDir()
	aptHosts(t, root, `[]`)
	writeFile(t, root, "src/tool/install.sh", "echo plain\n")
	hosts, err := ReadAptHosts(root)
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}

	problems, err := AptHosts(load(t, root), hosts)

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// Every feature of the repository that sources the library builds with the apt hosts.
func TestAptHostsAcceptsTheRepository(t *testing.T) {
	root := filepath.Join("..", "..")
	hosts, err := ReadAptHosts(root)
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}

	problems, err := AptHosts(load(t, root), hosts)

	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// Each apt host is asked for the fields of a build entry.
func TestReadAptHostsNamesEachMissingField(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "lib/apt-hosts.json", `[
	  { "name": "`+fixture.AptHost+`", "ports": [80], "description": "Packages apt installs" },
	  { "name": "`+fixture.SecurityHost+`", "ports": [] },
	  "`+fixture.MirrorHost+`" ]`)

	_, err := ReadAptHosts(root)

	want := "lib/apt-hosts.json: [1] needs a ports\n" +
		"lib/apt-hosts.json: [1] needs a description\n" +
		"lib/apt-hosts.json: [2] needs a name\n" +
		"lib/apt-hosts.json: [2] needs a ports\n" +
		"lib/apt-hosts.json: [2] needs a description"
	// Report a result that differs from the expected one
	if err == nil || err.Error() != want {
		t.Errorf("ReadAptHosts error = %v\nwant %s", err, want)
	}
}
