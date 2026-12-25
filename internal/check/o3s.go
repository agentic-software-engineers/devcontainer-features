// Package check holds the repository's checks and the syncs that keep generated parts current.
// Each check returns one line for each problem, led by the file or feature it concerns.
package check

import (
	"encoding/json"
	"fmt"
	"net/textproto"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// kinds names the lists of an o3s section in reading order, each with the fields its entries need.
var kinds = []struct {
	name   string
	fields []string
}{
	{"build", []string{"name", "description", "ports"}},
	{"run", []string{"name", "description", "ports"}},
	{"job", []string{"name", "description", "ports"}},
	{"oauth", []string{"name", "token", "description"}},
	{"env", []string{"name", "description", "value"}},
	{"files", []string{"name", "description", "target", "contentFile"}},
	{"keys", []string{"name", "kind"}},
}

// phases names the lists of hosts, whose entries carry their credentials as secrets.
var phases = []string{"build", "run", "job"}

// injects names the places a secret goes, beside one header the binding names after "header:".
var injects = []string{"header", "query", "body", "cert"}

// helpers names the credential helpers that hand a secret's marker to a tool in the cage.
var helpers = []string{"docker", "git", "npm", "pip"}

var (
	// envName matches a secret's name, the environment variable it travels in.
	envName = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
	// headerName matches a header's name, a token of RFC 9110.
	headerName = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")
	// keyName matches a key's name, lowercase words joined by hyphens.
	keyName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	// methodName matches an HTTP method in upper case.
	methodName = regexp.MustCompile(`^[A-Z]+(-[A-Z]+)*$`)
	// pathGlob matches a path glob, which starts at the root and holds the path alone.
	pathGlob = regexp.MustCompile(`^/[^?#\s]*$`)
	// tokenURL matches a sign-in's endpoint, an HTTPS address on port 443 with a path alone.
	tokenURL = regexp.MustCompile(`^https://[A-Za-z0-9.-]+/[^?#\s]*$`)
	// answerField matches the field of an endpoint's answer that holds a key, one top-level JSON name.
	answerField = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// bindingLists names the lists of a secret binding, each with the rule its entries meet and the
// form a problem asks for.
var bindingLists = []struct {
	name string
	fits func(string) bool
	want string
}{
	{"inject", knownInject, "header, header:<Name> in canonical form, query, body or cert"},
	{"methods", methodName.MatchString, "an HTTP method in upper case like GET"},
	{"paths", knownGlob, "a path like /v4/** with ** as a whole segment and the query left out"},
	{"helper", func(name string) bool { return slices.Contains(helpers, name) }, "docker, git, npm or pip"},
}

// oauthFields names the fields of a sign-in, which leaves passthrough to the user.
var oauthFields = []string{"name", "token", "revoke", "standins", "keys", "description"}

// keyEndpointFields names the fields of a sign-in's key endpoint, its address and the field of its
// answer that holds the key.
var keyEndpointFields = []string{"url", "field"}

// keyKinds names the kinds of key a feature uses.
var keyKinds = []string{"age", "ssh"}

// O3s keeps every feature's o3s metadata in one shape: lists of entries that each carry the fields
// their kind needs, hosts whose credentials sit in secret bindings, and files that land in the
// tool's admin layer with their content in a file inside the feature folder.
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
			say("%s sits beside the sections build, run, job, oauth, env, files and keys", key)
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
			for _, field := range kind.fields {
				// Name the field when its value is empty
				if empty(entryField(entry, field)) {
					say("%s[%d] needs a %s", kind.name, i, field)
				}
			}
		}
	}

	// Check the secrets of each host in each phase
	for _, phase := range phases {
		hosts, _ := list(section, phase)
		// Read each host's credentials
		for i, host := range hosts {
			problems = append(problems, secretProblems(f, fmt.Sprintf("%s[%d]", phase, i), host)...)
		}
	}

	problems = append(problems, oauthProblems(f, section)...)

	keys, _ := list(section, "keys")
	// Ask each key for a known kind
	for i, entry := range keys {
		name := entryField(entry, "name")
		// Ask a given name for lowercase words joined by hyphens
		if !empty(name) && !keyName.MatchString(text(name)) {
			say("keys[%d].name is %s, want lowercase words joined by hyphens", i, text(name))
		}
		kind := entryField(entry, "kind")
		// Name a kind outside the known ones
		if !empty(kind) && !slices.Contains(keyKinds, text(kind)) {
			say("keys[%d] has kind %s, where age and ssh are known", i, text(kind))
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

// oauthProblems names each problem of a feature's sign-ins, which each carry an env name, a token
// endpoint, an optional revoke endpoint, an optional standins switch and optional key endpoints,
// and which a run host binds in its secrets.
func oauthProblems(f feature.Feature, section *feature.Object) []string {
	var problems []string
	say := func(format string, args ...any) {
		problems = append(problems, "src/"+f.Name+": "+fmt.Sprintf(format, args...))
	}

	bound := map[string]bool{}
	hosts, _ := list(section, "run")
	// Gather the secrets the run hosts bind
	for _, host := range hosts {
		object, isObject := host.(*feature.Object)
		// Read secrets from a host object
		if !isObject {
			continue
		}
		bindings, _ := list(object, "secrets")
		// Take each binding's name
		for _, binding := range bindings {
			bound[text(entryField(binding, "name"))] = true
		}
	}

	signins, _ := list(section, "oauth")
	named := map[string]bool{}
	// Check each sign-in on its own
	for i, entry := range signins {
		object, isObject := entry.(*feature.Object)
		// Read the fields of a sign-in object
		if !isObject {
			continue
		}
		// Name each key beside the sign-in's fields
		for _, key := range object.Keys() {
			// Name a key outside the fields
			if !slices.Contains(oauthFields, key) {
				say("oauth[%d] carries %s beside name, token, revoke, standins, keys and description", i, key)
			}
		}

		name := entryField(entry, "name")
		// Ask a given name for an environment variable's form
		if !empty(name) && !envName.MatchString(text(name)) {
			say("oauth[%d].name is %s, want an uppercase env name", i, text(name))
		}
		// Hold each sign-in to its own name, which its bindings and the user's settings refer to
		if !empty(name) && named[text(name)] {
			say("oauth[%d] names %s a second time, want one sign-in per name", i, text(name))
		}
		named[text(name)] = true

		// Read each endpoint of the sign-in
		for _, field := range []string{"token", "revoke"} {
			endpoint := entryField(entry, field)
			// Move on past an absent endpoint, and past a missing token the required fields name
			if endpoint == nil || (field == "token" && empty(endpoint)) {
				continue
			}
			// Ask each given endpoint for an HTTPS address on port 443 with a path alone
			if !tokenURL.MatchString(text(endpoint)) {
				say("oauth[%d].%s is %s, want an https address on port 443 with a path and neither query nor fragment", i, field, text(endpoint))
			}
		}

		standins, given := object.Get("standins")
		// Ask a given standins for a boolean
		if _, isBool := standins.(bool); given && !isBool {
			say("oauth[%d].standins must be a boolean", i)
		}

		problems = append(problems, keyEndpointProblems(f, fmt.Sprintf("oauth[%d].keys", i), object)...)

		// Ask for a run host that binds a well-formed sign-in, which carries its tokens there
		if envName.MatchString(text(name)) && !bound[text(name)] {
			say("oauth[%d] names %s, which needs a binding in the secrets of a run host", i, text(name))
		}
	}

	// Keep each sign-in's tokens in headers on every host that binds it
	for _, phase := range phases {
		hosts, _ := list(section, phase)
		// Read the bindings of each host in the phase
		for i, host := range hosts {
			object, isObject := host.(*feature.Object)
			// Read secrets from a host object
			if !isObject {
				continue
			}
			bindings, _ := list(object, "secrets")
			// Look at the bindings of a sign-in
			for j, binding := range bindings {
				name := text(entryField(binding, "name"))
				// Move on past a binding of another secret
				if !named[name] {
					continue
				}
				sites, _ := texts(entryField(binding, "inject"))
				// Name each site outside the headers
				for _, site := range sites {
					// Name a site that sends the token beside the headers
					if site != "header" && !strings.HasPrefix(site, "header:") {
						say("%s[%d].secrets[%d] puts sign-in %s in %s, want a header", phase, i, j, name, site)
					}
				}
			}
		}
	}
	return problems
}

// keyEndpointProblems names each problem of a sign-in's key endpoints, which each carry the HTTPS
// address that mints a long-lived key from the sign-in and the top-level field of its answer that
// holds the key.
func keyEndpointProblems(f feature.Feature, at string, signin *feature.Object) []string {
	var problems []string
	say := func(format string, args ...any) {
		problems = append(problems, "src/"+f.Name+": "+fmt.Sprintf(format, args...))
	}

	endpoints, isList := list(signin, "keys")
	// Ask for a list where the keys hold something else
	if !isList {
		say("%s must be a list", at)
		return problems
	}
	// Check each key endpoint on its own
	for i, entry := range endpoints {
		object, isObject := entry.(*feature.Object)
		// Ask for an object with an address and a field
		if !isObject {
			say("%s[%d] must be an object with url and field", at, i)
			continue
		}
		// Name each key beside the endpoint's fields
		for _, key := range object.Keys() {
			// Name a key outside the fields
			if !slices.Contains(keyEndpointFields, key) {
				say("%s[%d] carries %s beside url and field", at, i, key)
			}
		}
		// Name each field the endpoint leaves empty
		for _, field := range keyEndpointFields {
			// Name the field when its value is empty
			if empty(entryField(entry, field)) {
				say("%s[%d] needs a %s", at, i, field)
			}
		}

		url := entryField(entry, "url")
		// Ask a given address for HTTPS on port 443 with a path alone
		if !empty(url) && !tokenURL.MatchString(text(url)) {
			say("%s[%d].url is %s, want an https address on port 443 with a path and neither query nor fragment", at, i, text(url))
		}
		field := entryField(entry, "field")
		// Ask a given field for one top-level JSON name
		if !empty(field) && !answerField.MatchString(text(field)) {
			say("%s[%d].field is %s, want one top-level name of letters, digits, _ and -", at, i, text(field))
		}
	}
	return problems
}

// secretProblems names each problem of one host's credentials, which sit in a list of secret
// bindings that each name their variable, where it goes, the requests it serves and its helpers.
func secretProblems(f feature.Feature, at string, host any) []string {
	var problems []string
	say := func(format string, args ...any) {
		problems = append(problems, "src/"+f.Name+": "+fmt.Sprintf(format, args...))
	}

	// Keep each credential inside the host's secrets
	for _, field := range []string{"secret", "inject"} {
		// Name a credential field on the host itself
		if entryField(host, field) != nil {
			say("%s carries %s, which belongs in an entry of secrets", at, field)
		}
	}

	object, isObject := host.(*feature.Object)
	// Read secrets from a host object
	if !isObject {
		return problems
	}
	bindings, isList := list(object, "secrets")
	// Ask for a list where the secrets hold something else
	if !isList {
		say("%s.secrets must be a list", at)
		return problems
	}
	bound := map[string]bool{}
	// Check each binding on its own
	for i, binding := range bindings {
		item := fmt.Sprintf("%s.secrets[%d]", at, i)
		name := entryField(binding, "name")
		// Hold each secret to one binding per host, which lists all its sites and paths
		if !empty(name) && bound[text(name)] {
			say("%s binds %s a second time, want one binding per secret on a host", item, text(name))
		}
		bound[text(name)] = true
		// Name each field the binding leaves empty
		for _, field := range []string{"name", "inject"} {
			// Name the field when its value is empty
			if empty(entryField(binding, field)) {
				say("%s needs a %s", item, field)
			}
		}

		// Ask a given name for an environment variable's form
		if !empty(name) && !envName.MatchString(text(name)) {
			say("%s.name is %s, want an uppercase env name", item, text(name))
		}

		// Keep the binding's end with the user, who sets it on the host
		if entryField(binding, "expires") != nil {
			say("%s sets expires, which the user sets on the host", item)
		}

		// Read each list of the binding
		for _, list := range bindingLists {
			entries, isList := texts(entryField(binding, list.name))
			// Ask for a list of texts
			if !isList {
				say("%s.%s must be a list of texts", item, list.name)
				continue
			}
			// Name each entry beyond the list's rule
			for _, entry := range entries {
				// Name an entry in another form
				if !list.fits(entry) {
					say("%s.%s holds %s, want %s", item, list.name, entry, list.want)
				}
			}
		}

		sites, _ := texts(entryField(binding, "inject"))
		// Keep a client certificate apart from the sites of a request, as it fills the secret whole
		if slices.Contains(sites, "cert") && len(sites) > 1 {
			say("%s.inject holds cert beside other sites, want cert alone", item)
		}
	}
	return problems
}

// knownInject reports whether an inject names a known place, or one header by its canonical name.
func knownInject(inject string) bool {
	header, named := strings.CutPrefix(inject, "header:")
	// Read a site that names one header by that name
	if named {
		return headerName.MatchString(header) && textproto.CanonicalMIMEHeaderKey(header) == header
	}
	return slices.Contains(injects, inject)
}

// knownGlob reports whether a path glob starts at the root, holds the path alone, and keeps ** as a
// whole segment.
func knownGlob(glob string) bool {
	// Take a glob in the path's own characters
	if !pathGlob.MatchString(glob) {
		return false
	}
	// Read each segment of the glob
	for segment := range strings.SplitSeq(glob, "/") {
		// Name a segment that holds ** among other characters
		if strings.Contains(segment, "**") && segment != "**" {
			return false
		}
	}
	return true
}

// texts returns a list of texts, reading an absent value as an empty list.
func texts(value any) ([]string, bool) {
	// Read an absent list as an empty one
	if value == nil {
		return nil, true
	}
	entries, isList := value.([]any)
	// Ask for a list
	if !isList {
		return nil, false
	}
	var out []string
	// Take each entry as a text
	for _, entry := range entries {
		entry, isString := entry.(string)
		// Ask each entry for a text
		if !isString {
			return nil, false
		}
		out = append(out, entry)
	}
	return out, true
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
