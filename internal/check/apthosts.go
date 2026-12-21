package check

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// AptHostsFile lists the hosts apt reaches, which join the build list of every feature whose install
// script sources the library.
const AptHostsFile = "lib/apt-hosts.json"

// ReadAptHosts reads the apt hosts the library declares.
func ReadAptHosts(root string) ([]any, error) {
	data, err := os.ReadFile(filepath.Join(root, AptHostsFile))
	// Hand back an apt hosts file that fails to read
	if err != nil {
		return nil, err
	}
	value, err := feature.DecodeValue(data)
	// Hand the error back with what it concerns
	if err != nil {
		return nil, fmt.Errorf("%s: %w", AptHostsFile, err)
	}
	hosts, isList := value.([]any)
	// Ask for a list of hosts
	if !isList {
		return nil, fmt.Errorf("%s: needs a list of hosts", AptHostsFile)
	}
	var problems []string
	// Ask each host for the fields of a build entry
	for i, host := range hosts {
		// Name each field the host leaves empty
		for _, field := range []string{"name", "ports", "description"} {
			// Name the field when its value is empty
			if empty(entryField(host, field)) {
				problems = append(problems, fmt.Sprintf("%s: [%d] needs a %s", AptHostsFile, i, field))
			}
		}
	}
	// Name every problem at once
	if len(problems) > 0 {
		return nil, errors.New(strings.Join(problems, "\n"))
	}
	return hosts, nil
}

// WithAptHosts gives a feature's build list the apt hosts: it keeps the feature's own hosts, takes
// each apt host as the library declares it, and sorts the list by name.
func WithAptHosts(metadata *feature.Object, hosts []any) {
	names := map[string]bool{}
	// Collect the names of the apt hosts
	for _, host := range hosts {
		names[text(entryField(host, "name"))] = true
	}

	build, _ := metadata.Get("customizations", "o3s", "build")
	current, _ := build.([]any)
	merged := []any{}
	// Keep the feature's own hosts
	for _, host := range current {
		// Keep a host the library leaves to the feature
		if !names[text(entryField(host, "name"))] {
			merged = append(merged, host)
		}
	}
	merged = append(merged, hosts...)
	sort.SliceStable(merged, func(i, j int) bool {
		return text(entryField(merged[i], "name")) < text(entryField(merged[j], "name"))
	})
	metadata.Set(merged, "customizations", "o3s", "build")
}

// AptHosts names each feature that sources the library and whose build list differs from the one
// the sync writes.
func AptHosts(features []feature.Feature, hosts []any) ([]string, error) {
	var problems []string
	// Compare each library user's metadata with its synced form
	for _, f := range features {
		// Take the features whose install script sources the library
		if !f.Sources("install.sh", "lib.sh") {
			continue
		}
		synced, err := withAptHosts(f, hosts)
		// Hand back metadata that fails to take the apt hosts
		if err != nil {
			return nil, err
		}
		// Name a feature whose metadata differs from its synced form
		if !bytes.Equal(synced, f.Raw) {
			problems = append(problems, f.Path+": run `go run ./cmd/features sync` to add the apt hosts to its build list")
		}
	}
	return problems, nil
}

// SyncAptHosts writes the apt hosts into the build list of each feature that sources the library.
func SyncAptHosts(features []feature.Feature, hosts []any) error {
	// Write each library user's metadata in its synced form
	for _, f := range features {
		// Take the features whose install script sources the library
		if !f.Sources("install.sh", "lib.sh") {
			continue
		}
		synced, err := withAptHosts(f, hosts)
		// Hand back metadata that fails to take the apt hosts
		if err != nil {
			return err
		}
		// Hand back metadata that fails to write
		if err := os.WriteFile(filepath.Join(f.Dir, feature.MetadataFile), synced, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// withAptHosts returns a feature's metadata text with the apt hosts in its build list, leaving the
// loaded feature as it is.
func withAptHosts(f feature.Feature, hosts []any) ([]byte, error) {
	metadata, err := feature.Decode(f.Raw)
	// Hand the error back with what it concerns
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.Path, err)
	}
	WithAptHosts(metadata, hosts)
	return feature.Encode(metadata)
}
