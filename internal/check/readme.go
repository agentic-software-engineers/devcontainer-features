package check

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// imagePrefix leads the image each README row names.
const imagePrefix = "ghcr.io/agentic-software-engineers/devcontainer-features/"

// iconCell matches the Icon cell: empty, or one simple-icons mark 40 px wide, in its default colour
// or white on dark pages.
const iconCell = `(?:<img src="https://cdn\.simpleicons\.org/([a-z0-9]+)(?:/_/white)?" alt="" width="40">)?`

// Readme keeps every feature's description and icon equal to its README row, which names the
// feature once, with an Icon cell that is empty or one 40 px wide simple-icons mark, the one
// customizations.ase.icon names.
func Readme(root string, features []feature.Feature) []string {
	// Read an absent README as an empty one, which names every feature as missing
	text, _ := os.ReadFile(filepath.Join(root, "README.md"))
	lines := strings.Split(string(text), "\n")

	var problems []string
	// Compare each feature with its row, found by the image the row names
	for _, f := range features {
		// Name the first difference between the feature and its row
		if problem := readmeProblem(f, lines); problem != "" {
			problems = append(problems, "src/"+f.Name+": "+problem)
		}
	}
	return problems
}

// readmeProblem names the first difference between a feature and its README row, or returns an
// empty text when they match.
func readmeProblem(f feature.Feature, lines []string) string {
	image := regexp.QuoteMeta(" | `" + imagePrefix + f.Name + "` |")
	anyRow := regexp.MustCompile(`^\| .*` + image)
	row := regexp.MustCompile(`^\| ` + iconCell + ` \| [^|]+ \| (.+)` + image)

	found := false
	var match []string
	// Find a line that names the image, and the first one in the row's shape
	for _, line := range lines {
		found = found || anyRow.MatchString(line)
		// Take the cells of the first line in the row's shape
		if match == nil {
			match = row.FindStringSubmatch(line)
		}
	}
	// Ask for a row
	if !found {
		return "needs a README row"
	}
	// Ask for an Icon cell in shape
	if match == nil {
		return "the Icon cell is empty or one 40 px simple-icons mark"
	}

	description, _ := f.Metadata.Get("description")
	icon, _ := f.Metadata.Get("customizations", "ase", "icon")
	// Compare the description with the row's
	if textOrEmpty(description) != match[2] {
		return "the description differs from its README line"
	}
	// Compare the icon with the row's mark
	if textOrEmpty(icon) != match[1] {
		return "the Icon cell differs from customizations.ase.icon"
	}
	return ""
}

// textOrEmpty returns a value as text, reading null as an empty text.
func textOrEmpty(value any) string {
	// Read null as an empty text
	if value == nil {
		return ""
	}
	return text(value)
}
