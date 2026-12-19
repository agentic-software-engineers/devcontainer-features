package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// The check passes on the repository and counts what it read.
func TestCheckPassesOnTheRepository(t *testing.T) {
	var stdout, stderr bytes.Buffer

	status := run([]string{"check", filepath.Join("..", "..")}, &stdout, &stderr)

	if status != 0 || stderr.Len() != 0 || !strings.HasSuffix(stdout.String(), " copies checked\n") {
		t.Errorf("status %d, stdout %q, stderr %q", status, stdout.String(), stderr.String())
	}
}

// A command outside check and sync prints the usage and exits 2.
func TestRunNamesTheUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer

	status := run([]string{"build"}, &stdout, &stderr)

	if status != 2 || !strings.HasPrefix(stderr.String(), "usage: features check|sync") {
		t.Errorf("status %d, stderr %q", status, stderr.String())
	}
}
