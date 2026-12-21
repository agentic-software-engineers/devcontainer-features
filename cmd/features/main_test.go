package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agentic-software-engineers/devcontainer-features/internal/fixture"
)

// The check passes on the repository and counts what it read.
func TestCheckPassesOnTheRepository(t *testing.T) {
	var stdout, stderr bytes.Buffer

	status := run([]string{"check", filepath.Join("..", "..")}, &stdout, &stderr)

	// Report a result that differs from the expected one
	if status != 0 || stderr.Len() != 0 || !strings.HasSuffix(stdout.String(), " copies checked\n") {
		t.Errorf("status %d, stdout %q, stderr %q", status, stdout.String(), stderr.String())
	}
}

// A command outside check and sync prints the usage and exits 2.
func TestRunNamesTheUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer

	status := run([]string{"build"}, &stdout, &stderr)

	// Report a result that differs from the expected one
	if status != 2 || !strings.HasPrefix(stderr.String(), "usage: features check|sync") {
		t.Errorf("status %d, stderr %q", status, stderr.String())
	}
}

// The extension check reads its flags before the logs folder and the ids, and counts every extension.
func TestExtensionsReadsItsArguments(t *testing.T) {
	logs := t.TempDir()
	var stdout, stderr bytes.Buffer

	status := run([]string{"extensions", "-on-command", fixture.OtherExtension + "," + fixture.BuiltinExtension, logs, fixture.Extension}, &stdout, &stderr)

	// Report a result that differs from the expected one
	if status != 1 || stdout.String() != "3 extensions checked\n" || stderr.String() != fixture.Extension+": did not activate\n" {
		t.Errorf("status %d, stdout %q, stderr %q", status, stdout.String(), stderr.String())
	}
}
