package fixture

import (
	"strings"
	"testing"
)

// Every name in fixture.env carries a value.
func TestEveryNameCarriesAValue(t *testing.T) {
	text := env

	parsed := parse(text)

	// Check each assignment of the file
	for _, line := range strings.Split(text, "\n") {
		name, _, found := strings.Cut(line, "=")
		// Ask each assignment for its value
		if found && !strings.HasPrefix(line, "#") && parsed[name] == "" {
			t.Errorf("%s needs a value", name)
		}
	}
}

// The package exposes the values of the file.
func TestThePackageReadsTheFile(t *testing.T) {
	host := Host

	extension := Extension

	// Report a value that differs from the file's
	if host != "example.com" || extension != "example.tool" {
		t.Errorf("Host = %q, Extension = %q", host, extension)
	}
}
