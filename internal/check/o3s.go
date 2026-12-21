// Package check holds the repository's checks and the syncs that keep generated parts current.
// Each check returns one line for each problem, led by the file or feature it concerns.
package check

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// kinds names the lists of an o3s section in reading order, each with the fields its entries need
// beside their name and description.
var kinds = []struct {
	name   string
	fields []string
}{
	{"build", []string{"ports"}},
	{"run", []string{"ports"}},
	{"env", []string{"value"}},
	{"files", []string{"target", "contentFile"}},
}

// O3s keeps every feature's o3s metadata in one shape: lists of entries that each carry a name and
// a description, plus the fields their kind needs, and files that land in the tool's admin layer
// with their content in a file inside the feature folder.
func O3s(features []feature.Feature) []string {
	var problems []string
	// Check each feature's section on its own
	for _, f := range features {
		problems = append(problems, o3sProblems(f)...)
	}
	return problems
}

// o3sProblems names each problem of one feature's o3s section.
func o3sProblems(f feature.Feature) []string {
	var problems []string
	say := func(format string, args ...any) {
		problems = append(problems, "src/"+f.Name+": "+fmt.Sprintf(format, args...))
	}

	value, _ := f.Metadata.Get("customizations", "o3s")
	section, isObject := value.(*feature.Object)
	// Ask for a section, which holds the lists
	if !isObject {
		say("needs an o3s section")
		return problems
	}

	// Name each key beside the lists
	for _, key := range section.Keys() {
		// Name a key outside the kinds
		if !isKind(key) {
			say("%s sits beside the sections build, run, env and files", key)
		}
	}

	// Ask each entry of each list for the fields its kind needs
	for _, kind := range kinds {
		entries, isList := list(section, kind.name)
		// Ask for a list where the kind holds something else
		if !isList {
			say("%s must be a list", kind.name)
			continue
		}
		// Read each entry's fields in order
		for i, entry := range entries {
			// Name each field the entry leaves empty
			for _, field := range append([]string{"name", "description"}, kind.fields...) {
				// Name the field when its value is empty
				if empty(entryField(entry, field)) {
					say("%s[%d] needs a %s", kind.name, i, field)
				}
			}
		}
	}

	files, _ := list(section, "files")
	// Keep each file in the admin layer, with its content in a file of the feature
	for i, entry := range files {
		// Name a target in the state dir, which the tool writes
		if strings.Contains(text(entryField(entry, "target")), "${stateDir}") {
			say("files[%d] targets the state dir, which the tool can write", i)
		}
	}
	// Check each content file
	for i, entry := range files {
		file, isString := entryField(entry, "contentFile").(string)
		// Read the content file the entry names
		if isString && file != "" {
			// Name the first rule the content file misses
			if problem := contentProblem(f.Dir, file); problem != "" {
				say("files[%d] %s", i, problem)
			}
		}
	}
	return problems
}

// contentProblem names the first rule a content file misses, in the order containment, presence
// and format, or returns an empty text when the file meets them all.
func contentProblem(dir, file string) string {
	dirReal, err := filepath.EvalSymlinks(dir)
	// Ask for a feature folder that resolves
	if err != nil {
		return "needs its feature folder to resolve"
	}
	path := file
	// Read a relative path from the feature folder
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	resolved := resolve(path)
	// Keep the file inside the feature folder
	if !strings.HasPrefix(resolved, dirReal+string(filepath.Separator)) {
		return "needs its contentFile inside the feature folder"
	}
	data, err := os.ReadFile(resolved)
	// Ask for the file
	if err != nil {
		return "needs its contentFile " + file + " in the feature folder"
	}
	// Read the format from the extension
	switch filepath.Ext(file) {
	case ".json":
		// Parse JSON settings as an object
		if _, err := feature.Decode(data); err != nil {
			return "needs its contentFile to parse as JSON"
		}
	case ".toml":
		// Parse TOML settings
		var settings map[string]any
		// Ask for settings that parse as TOML
		if err := toml.Unmarshal(data, &settings); err != nil {
			return "needs its contentFile to parse as TOML"
		}
	default:
		// Ask for settings in a file of any other format
		if len(data) == 0 {
			return "needs its contentFile to hold settings"
		}
	}
	return ""
}

// resolve follows every link in a path, and keeps the missing end of the path as written.
func resolve(path string) string {
	path = filepath.Clean(path)
	// Take the resolved path where every part exists
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	parent := filepath.Dir(path)
	// Keep the root as it is
	if parent == path {
		return path
	}
	return filepath.Join(resolve(parent), filepath.Base(path))
}

// isKind reports whether a key names one of the lists.
func isKind(key string) bool {
	// Compare the key with each kind
	for _, kind := range kinds {
		// Match the kind of this name
		if kind.name == key {
			return true
		}
	}
	return false
}

// list returns the list under a key, reading an absent key, null or false as an empty list.
func list(section *feature.Object, key string) ([]any, bool) {
	value, _ := section.Get(key)
	// Read an absent list as an empty one
	if value == nil || value == false {
		return nil, true
	}
	entries, isList := value.([]any)
	return entries, isList
}

// entryField returns a field of an object entry, and nil for any other entry.
func entryField(entry any, name string) any {
	object, isObject := entry.(*feature.Object)
	// Read fields from an object only
	if !isObject {
		return nil
	}
	value, _ := object.Get(name)
	return value
}

// empty reports whether a value is null, false, zero, an empty text or an empty list.
func empty(value any) bool {
	// Compare the value with the empty value of its type
	switch value := value.(type) {
	case nil:
		return true
	case bool:
		return !value
	case string:
		return value == ""
	case []any:
		return len(value) == 0
	case json.Number:
		number, err := value.Float64()
		return err == nil && number == 0
	}
	return false
}

// text returns a value as text, with a text as it is and any other value in its JSON spelling.
func text(value any) string {
	// Take a text as it is
	if value, isString := value.(string); isString {
		return value
	}
	out, _ := json.Marshal(value)
	return string(out)
}
