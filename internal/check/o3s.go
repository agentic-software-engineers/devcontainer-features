// Package check holds the repository's checks and the syncs that keep generated parts current.
// Each check returns one line for each problem, led by the file or feature it concerns.
package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/agentic-software-engineers/o3s/schema"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	textmessage "golang.org/x/text/message"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// schemaBase is the address the o3s schemas sit at side by side, so their relative references
// resolve among them.
const schemaBase = "https://github.com/agentic-software-engineers/o3s/schema/"

// featureSchema names the schema a feature's o3s section follows.
const featureSchema = "feature.schema.json"

// printer writes the schema's reports in English.
var printer = textmessage.NewPrinter(language.English)

// section holds the parts of a feature's o3s section that the rules across entries read.
type section struct {
	Build []host     `json:"build"`
	Run   []host     `json:"run"`
	Job   []host     `json:"job"`
	OAuth []signIn   `json:"oauth"`
	Files []fileSpec `json:"files"`
}

// host is a host a feature reaches, with the secrets bound to it.
type host struct {
	Secrets []binding `json:"secrets"`
}

// binding is one secret a host carries, with the sites it travels in.
type binding struct {
	Name   string   `json:"name"`
	Inject []string `json:"inject"`
}

// signIn is a sign-in a feature describes, by the name its bindings refer to.
type signIn struct {
	Name string `json:"name"`
}

// fileSpec is a file a feature places, with the file in its folder that holds the content.
type fileSpec struct {
	ContentFile string `json:"contentFile"`
}

// O3s holds every feature's o3s section to the schema o3s publishes, and to the rules across its
// entries: one binding per secret on a host, one sign-in per name, a run binding and header sites
// for each sign-in, and content files that sit in the feature folder and parse.
func O3s(features []feature.Feature) []string {
	compiled, err := compileSchema()
	// Name a schema that fails to compile, which every feature depends on
	if err != nil {
		return []string{"o3s schema: " + err.Error()}
	}
	var problems []string
	// Check each feature's section on its own
	for _, f := range features {
		problems = append(problems, o3sProblems(compiled, f)...)
	}
	return problems
}

// compileSchema compiles the feature schema, with every schema of the package added under one base.
func compileSchema() (*jsonschema.Schema, error) {
	compiler := jsonschema.NewCompiler()
	names, err := fs.Glob(schema.FS, "*.json")
	// Hand back a pattern that fails to match
	if err != nil {
		return nil, err
	}
	// Add each schema of the package, so references among them resolve
	for _, name := range names {
		data, err := schema.FS.ReadFile(name)
		// Hand back a schema that fails to read
		if err != nil {
			return nil, err
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		// Hand back a schema that fails to parse
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		// Hand back a schema that fails to register
		if err := compiler.AddResource(schemaBase+name, doc); err != nil {
			return nil, err
		}
	}
	return compiler.Compile(schemaBase + featureSchema)
}

// o3sProblems names each problem of one feature's o3s section, first against the schema and then,
// for a section in the schema's shape, across its entries.
func o3sProblems(compiled *jsonschema.Schema, f feature.Feature) []string {
	var problems []string
	say := func(problem string) {
		problems = append(problems, "src/"+f.Name+": "+problem)
	}

	value, given := f.Metadata.Get("customizations", "o3s")
	// Ask for a section, which every feature declares
	if !given {
		say("needs an o3s section")
		return problems
	}
	data, err := json.Marshal(value)
	// Name a section that fails to encode
	if err != nil {
		say("needs an o3s section that encodes as JSON")
		return problems
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	// Name a section that fails to parse
	if err != nil {
		say("needs an o3s section that parses as JSON")
		return problems
	}

	// Name each place the section leaves the schema, as the rules across entries read its shape
	if err := compiled.Validate(doc); err != nil {
		// Name each line of the schema's report
		for _, line := range schemaLines(err) {
			say(line)
		}
		return problems
	}
	var s section
	// Name a section the rules across entries fail to read
	if err := json.Unmarshal(data, &s); err != nil {
		say("needs an o3s section in the schema's shape")
		return problems
	}
	// Name each rule across entries the section misses
	for _, line := range entryProblems(f.Dir, s) {
		say(line)
	}
	return problems
}

// schemaLines turns a schema's report into one line per failed rule, led by where the rule failed,
// in a stable order.
func schemaLines(err error) []string {
	var failure *jsonschema.ValidationError
	// Report an error outside validation as it is
	if !errors.As(err, &failure) {
		return []string{err.Error()}
	}
	var lines []string
	var walk func(*jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		// Name a rule that fails on its own, as each rule above it fails through one below
		if len(e.Causes) == 0 {
			lines = append(lines, describe(e)...)
		}
		// A failing schema the object refers to by $ref drops the fields it covers from evaluation, so
		// they read as unknown beside it, and the unknown fields follow once that schema passes
		referred := slices.ContainsFunc(e.Causes, func(cause *jsonschema.ValidationError) bool {
			_, isReference := cause.ErrorKind.(*kind.Reference)
			return isReference
		})
		// Follow each cause down to its own rule
		for _, cause := range e.Causes {
			// Follow the rules of the referred schema first, where it fails
			if !referred || !unevaluated(cause) {
				walk(cause)
			}
		}
	}
	walk(failure)
	slices.Sort(lines)
	return slices.Compact(lines)
}

// unevaluated reports whether a failure names a field that no rule of its object evaluated.
func unevaluated(e *jsonschema.ValidationError) bool {
	_, isFalse := e.ErrorKind.(*kind.FalseSchema)
	return isFalse && strings.HasSuffix(e.SchemaURL, "/unevaluatedProperties")
}

// describe writes a failed rule as lines led by where it failed, naming each field the schema
// leaves out by the object that carries it.
func describe(e *jsonschema.ValidationError) []string {
	at := location(e.InstanceLocation)
	// Word each failure by its kind
	switch failure := e.ErrorKind.(type) {
	case *kind.AdditionalProperties:
		var lines []string
		// Name each field beside the object's own
		for _, field := range failure.Properties {
			lines = append(lines, at+" carries "+field+", which the schema leaves out")
		}
		return lines
	case *kind.FalseSchema:
		// Name the field by the object that carries it
		if n := len(e.InstanceLocation); n > 0 {
			return []string{location(e.InstanceLocation[:n-1]) + " carries " + e.InstanceLocation[n-1] + ", which the schema leaves out"}
		}
		return []string{at + ": takes no value in the schema"}
	case *kind.Not:
		return []string{at + ": takes a form the schema turns away"}
	}
	return []string{at + ": " + e.ErrorKind.LocalizedString(printer)}
}

// location writes where a value sits in the section, as run[0].secrets[1].name, and the section
// itself as o3s.
func location(tokens []string) string {
	var out strings.Builder
	// Write each step into the section
	for _, token := range tokens {
		_, err := strconv.Atoi(token)
		// Write an index in brackets, and a key after a dot past the first step
		switch {
		case err == nil:
			out.WriteString("[" + token + "]")
		case out.Len() > 0:
			out.WriteString("." + token)
		default:
			out.WriteString(token)
		}
	}
	// Name the section itself where the rule fails at its top
	if out.Len() == 0 {
		return "o3s"
	}
	return out.String()
}

// entryProblems names each rule across a section's entries that it misses.
func entryProblems(dir string, s section) []string {
	var problems []string
	say := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	named := map[string]bool{}
	// Hold each sign-in to its own name, which its bindings and the user's settings refer to
	for i, entry := range s.OAuth {
		// Name a sign-in under a name an earlier one took
		if named[entry.Name] {
			say("oauth[%d] names %s a second time, want one sign-in per name", i, entry.Name)
		}
		named[entry.Name] = true
	}

	runBound := map[string]bool{}
	phases := []struct {
		name  string
		hosts []host
	}{{"build", s.Build}, {"run", s.Run}, {"job", s.Job}}
	// Read the bindings of each host in each phase
	for _, phase := range phases {
		// Read each host of the phase
		for i, h := range phase.hosts {
			bound := map[string]bool{}
			// Check each binding of the host
			for j, b := range h.Secrets {
				at := fmt.Sprintf("%s[%d].secrets[%d]", phase.name, i, j)
				// Hold each secret to one binding per host, which lists all its sites and paths
				if bound[b.Name] {
					say("%s binds %s a second time, want one binding per secret on a host", at, b.Name)
				}
				bound[b.Name] = true
				// Note the secrets the run hosts bind, where the sign-ins carry their tokens
				if phase.name == "run" {
					runBound[b.Name] = true
				}
				// Keep each sign-in's tokens in headers, on every host that binds it
				for _, site := range b.Inject {
					// Name a sign-in's site beside the headers
					if named[b.Name] && site != "header" && !strings.HasPrefix(site, "header:") {
						say("%s puts sign-in %s in %s, want a header", at, b.Name, site)
					}
				}
			}
		}
	}

	// Ask each sign-in for a run host that binds it, which carries its tokens there
	for i, entry := range s.OAuth {
		// Name a sign-in that no run host binds
		if !runBound[entry.Name] {
			say("oauth[%d] names %s, which needs a binding in the secrets of a run host", i, entry.Name)
		}
	}

	// Check each content file
	for i, entry := range s.Files {
		// Name the first rule the content file misses
		if problem := contentProblem(dir, entry.ContentFile); problem != "" {
			say("files[%d] %s", i, problem)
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
	resolved := resolve(filepath.Join(dir, file))
	// Keep the file inside the feature folder, wherever its links lead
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
