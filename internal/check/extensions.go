package check

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Accepted is one error line a feature accepts from one of its extensions, with the reason it
// accepts it.
type Accepted struct {
	Extension string `json:"extension"`
	Message   string `json:"message"`
	Reason    string `json:"reason"`
}

// hostExit matches the server's line for an extension host that exited.
var hostExit = regexp.MustCompile(`<[0-9]+> Extension Host Process exited with code: .*`)

// ReadAccepted reads a feature's accepted error lines and asks each for a reason.
func ReadAccepted(path string) ([]Accepted, error) {
	data, err := os.ReadFile(path)
	// Hand back the read error with its path
	if err != nil {
		return nil, err
	}
	var entries []Accepted
	// Read the file as a list of entries
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var problems []string
	// Ask each entry for its reason
	for _, entry := range entries {
		// Name an entry whose reason is empty
		if strings.TrimSpace(entry.Reason) == "" {
			problems = append(problems, entry.Extension+": the accepted line needs a reason: "+entry.Message)
		}
	}
	// Name every entry at once
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return entries, nil
}

// Extensions reads the logs of a VS Code server that a client opened. It asks each extension a start
// activates for its activation record, asks every named extension for a clean activation and own
// logs whose error lines the feature accepts, asks each accepted line to match a log line, and asks
// the extension host for a clean exit. Ids compare in lower case, as the host records them in the
// casing of each manifest.
func Extensions(logs string, started, onCommand []string, accepted []Accepted) []string {
	var problems []string
	records := strings.ToLower(readAll(glob(logs, "exthost*", "remoteexthost.log")))

	allowed := map[string]bool{}
	// Index the accepted lines by extension and message
	for _, entry := range accepted {
		allowed[strings.ToLower(entry.Extension)+"\t"+entry.Message] = true
	}
	seen := map[string]bool{}

	// Check each named extension in the host's records and in its own logs
	for i, id := range append(append([]string{}, started...), onCommand...) {
		key := strings.ToLower(id)
		// Ask each extension a start activates for its activation record
		if i < len(started) && !strings.Contains(records, "extensionservice#_doactivateextension "+key+",") {
			problems = append(problems, id+": did not activate")
		}
		// Name an extension whose activation threw
		if strings.Contains(records, "[error] activating extension "+key+" failed") {
			problems = append(problems, id+": failed to activate")
		}
		// Name each error line in the extension's own logs, and pass the ones the feature accepts
		for _, line := range ownErrors(logs, key) {
			entry := key + "\t" + message(line)
			// Pass an accepted line and remember its entry
			if allowed[entry] {
				seen[entry] = true
				continue
			}
			problems = append(problems, id+": logs an error: "+line)
		}
	}

	// Ask each accepted line to match a log line, so the list stays current
	for _, entry := range accepted {
		// Name an entry the logs leave unmatched
		if !seen[strings.ToLower(entry.Extension)+"\t"+entry.Message] {
			problems = append(problems, entry.Extension+": the accepted line is stale: "+entry.Message)
		}
	}

	// Name each extension host exit other than a clean one
	for _, line := range strings.Split(readAll([]string{filepath.Join(logs, "remoteagent.log")}), "\n") {
		exit := hostExit.FindString(line)
		// Name an exit with an error code or a signal
		if exit != "" && !strings.Contains(exit, "code: 0, signal: null.") {
			problems = append(problems, "the extension host exited: "+exit)
		}
	}
	return problems
}

// ownErrors returns the error lines of an extension's own logs, found in each host's folder named by
// the extension's id in any casing.
func ownErrors(logs, key string) []string {
	var lines []string
	// Read the logs of each folder named by the extension's id
	for _, dir := range glob(logs, "exthost*", "*") {
		// Take the folder whose name is the extension's id
		if strings.ToLower(filepath.Base(dir)) != key {
			continue
		}
		// Keep each error line of the folder's logs
		for _, line := range strings.Split(readAll(glob(dir, "*.log")), "\n") {
			// Keep a line at error level
			if strings.Contains(line, "[error]") {
				lines = append(lines, line)
			}
		}
	}
	return lines
}

// message returns the text after a line's error level, or the whole line when the level ends it.
func message(line string) string {
	_, after, found := strings.Cut(line, "[error] ")
	// Take the whole line when the level ends it
	if !found {
		return line
	}
	return after
}

// glob returns the paths that match a pattern below a folder, in name order.
func glob(dir string, pattern ...string) []string {
	paths, _ := filepath.Glob(filepath.Join(append([]string{dir}, pattern...)...))
	return paths
}

// readAll returns the text of the files that exist among the paths, one after another.
func readAll(paths []string) string {
	var text strings.Builder
	// Append each readable file
	for _, path := range paths {
		data, err := os.ReadFile(path)
		// Append a file that reads as a file
		if err == nil {
			text.Write(data)
		}
	}
	return text.String()
}
