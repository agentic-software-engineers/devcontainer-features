package check

import (
	"os"
	"path/filepath"
	"testing"
)

// aptHosts writes the library's apt hosts and one feature that sources the library, with the given
// build list.
func aptHosts(t *testing.T, root, build string) {
	t.Helper()
	writeFile(t, root, "lib/apt-hosts.json", `[
	  { "name": "archive.example.com", "ports": [80], "description": "Packages apt installs" } ]`)
	writeFile(t, root, "src/tool/install.sh", ". \"$(dirname \"$0\")/lib.sh\"\n")
	writeFile(t, root, "src/tool/devcontainer-feature.json",
		`{ "id": "tool", "customizations": { "o3s": { "build": `+build+`, "run": [] } } }`)
}

// The sync keeps the feature's own hosts, takes each apt host as the library declares it, and sorts
// the list by name.
func TestSyncAptHostsMergesTheBuildList(t *testing.T) {
	root := t.TempDir()
	aptHosts(t, root, `[
	  { "name": "zeta.example.com", "ports": [443], "description": "Release downloads" },
	  { "name": "archive.example.com", "ports": [8080], "description": "An earlier apt host" } ]`)
	hosts, err := ReadAptHosts(root)
	if err != nil {
		t.Fatal(err)
	}

	err = SyncAptHosts(load(t, root), hosts)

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
          "name": "archive.example.com",
          "ports": [
            80
          ],
          "description": "Packages apt installs"
        },
        {
          "name": "zeta.example.com",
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
	if string(data) != want {
		t.Errorf("metadata = %s\nwant %s", data, want)
	}
}

// A build list short of the apt hosts is named, and passes once synced.
func TestAptHostsNamesABuildListTheSyncCompletes(t *testing.T) {
	root := t.TempDir()
	aptHosts(t, root, `[]`)
	hosts, err := ReadAptHosts(root)
	if err != nil {
		t.Fatal(err)
	}

	before, _ := AptHosts(load(t, root), hosts)
	err = SyncAptHosts(load(t, root), hosts)
	after, _ := AptHosts(load(t, root), hosts)

	expect(t, before, "src/tool/devcontainer-feature.json: run `go run ./cmd/features sync` to add the apt hosts to its build list")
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
	if err != nil {
		t.Fatal(err)
	}

	problems, err := AptHosts(load(t, root), hosts)

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// Every feature of the repository that sources the library builds with the apt hosts.
func TestAptHostsAcceptsTheRepository(t *testing.T) {
	root := filepath.Join("..", "..")
	hosts, err := ReadAptHosts(root)
	if err != nil {
		t.Fatal(err)
	}

	problems, err := AptHosts(load(t, root), hosts)

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}
