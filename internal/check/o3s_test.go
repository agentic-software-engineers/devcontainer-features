package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/agentic-software-engineers/devcontainer-features/internal/fixture"
)

// o3sFeature writes a feature's metadata with the given o3s section.
func o3sFeature(t *testing.T, root, name, section string) {
	t.Helper()
	writeFile(t, root, "src/"+name+"/devcontainer-feature.json",
		`{ "id": "`+name+`", "customizations": { "o3s": `+section+` } }`)
}

// Metadata in the documented shape passes, with secret bindings, keys and content files in JSON,
// TOML and any other format.
func TestO3sAcceptsTheDocumentedShape(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "good", `{
	  "build": [ { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Release downloads" } ],
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Secret+`", "inject": "header:`+fixture.Header+`", "methods": ["GET", "P*"], "paths": ["/v1/*/items", "/v2/**"] },
	    { "name": "`+fixture.Secret+`", "inject": "header:Authorization", "helper": ["git"] },
	    { "name": "`+fixture.Secret+`", "inject": "query" } ] } ],
	  "job": [ { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Uploads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": "header" } ] } ],
	  "env": [ { "name": "TOOL_HOME", "value": "${stateDir}/home", "description": "Data in the state dir" } ],
	  "files": [
	    { "name": "config.toml", "target": "/etc/tool/config.toml", "contentFile": "o3s/config.toml", "description": "Tool config" },
	    { "name": "settings.json", "target": "/etc/tool/settings.json", "contentFile": "o3s/settings.json", "description": "Tool settings" },
	    { "name": "toolrc", "target": "/etc/toolrc", "contentFile": "o3s/toolrc", "description": "Tool defaults" } ],
	  "keys": [ { "name": "`+fixture.Key+`", "kind": "age" }, { "name": "`+fixture.Key+`", "kind": "ssh" } ] }`)
	writeFile(t, root, "src/good/o3s/config.toml", "# Keep telemetry off.\ntelemetry = false\n")
	writeFile(t, root, "src/good/o3s/settings.json", `{ "telemetry": false }`)
	writeFile(t, root, "src/good/o3s/toolrc", "telemetry=false\n")
	o3sFeature(t, root, "plain", `{}`)

	problems := O3s(load(t, root))

	expect(t, problems)
}

// The check asks every feature for a section.
func TestO3sAsksForASection(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "src/bare/devcontainer-feature.json", `{ "id": "bare" }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bare: needs an o3s section")
}

// A key beside the lists is named.
func TestO3sNamesAKeyBesideTheLists(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "unphased", `{ "hosts": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/unphased: hosts sits beside the sections build, run, job, env, files and keys")
}

// Each entry is asked for the fields its kind needs, and each kind for a list.
func TestO3sNamesEachMissingField(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "build": [ { "name": "`+fixture.OtherHost+`", "description": "Release downloads", "ports": [] } ],
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443] } ],
	  "env": { "TOOL_HOME": "x" },
	  "job": [ { "name": "`+fixture.OtherHost+`", "description": "Uploads", "ports": [443] } ],
	  "files": [ { "name": "", "target": "/etc/toolrc", "contentFile": false, "description": "Tool defaults" } ],
	  "keys": [ { "name": "`+fixture.Key+`" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: build[0] needs a ports",
		"src/bad: run[0] needs a description",
		"src/bad: env must be a list",
		"src/bad: files[0] needs a name",
		"src/bad: files[0] needs a contentFile",
		"src/bad: keys[0] needs a kind")
}

// A credential on the host itself is named in each phase, so every credential sits in a binding.
func TestO3sKeepsCredentialsInSecrets(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "build": [ { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Release downloads", "inject": ["header"] } ],
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secret": "`+fixture.Secret+`" } ],
	  "job": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Uploads", "secrets": { "name": "`+fixture.Secret+`" } } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: build[0] carries inject, which belongs in an entry of secrets",
		"src/bad: run[0] carries secret, which belongs in an entry of secrets",
		"src/bad: job[0].secrets must be a list")
}

// Each binding is asked for a name and a known inject, globs without a query and known helpers.
func TestO3sChecksEachSecretBinding(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	  { "inject": "header" },
	  { "name": "`+fixture.Secret+`" },
	  { "name": "`+fixture.Secret+`", "inject": "cookie" },
	  { "name": "`+fixture.Secret+`", "inject": "header:" },
	  { "name": "`+fixture.Secret+`", "inject": ["header"] },
	  { "name": "`+fixture.Secret+`", "inject": "header", "methods": "GET", "paths": ["/v1/items?page=1"] },
	  { "name": "`+fixture.Secret+`", "inject": "header", "helper": ["git", "cargo"] },
	  { "name": "`+fixture.Secret+`", "inject": "header", "helper": "git" } ] } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: run[0].secrets[0] needs a name",
		"src/bad: run[0].secrets[1] needs a inject",
		"src/bad: run[0].secrets[2] injects into cookie, where header, header:<Name>, query, body and cert are known",
		"src/bad: run[0].secrets[3] injects into header:, where header, header:<Name>, query, body and cert are known",
		`src/bad: run[0].secrets[4] injects into ["header"], where header, header:<Name>, query, body and cert are known`,
		"src/bad: run[0].secrets[5].methods must be a list of texts",
		"src/bad: run[0].secrets[5].paths holds /v1/items?page=1, which carries a ?",
		"src/bad: run[0].secrets[6].helper holds cargo, where docker, git, npm and pip are known",
		"src/bad: run[0].secrets[7].helper must be a list of texts")
}

// A key of an unknown kind is named.
func TestO3sNamesAnUnknownKeyKind(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "keys": [ { "name": "`+fixture.Key+`", "kind": "gpg" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: keys[0] has kind gpg, where age and ssh are known")
}

// A file target in the state dir is named.
func TestO3sKeepsTargetsInTheAdminLayer(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "files": [ { "name": "config.toml", "target": "${stateDir}/config.toml", "contentFile": "o3s/config.toml", "description": "Tool config" } ] }`)
	writeFile(t, root, "src/bad/o3s/config.toml", "telemetry = false\n")

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: files[0] targets the state dir, which the tool can write")
}

// A content file outside the feature folder is named, whether reached by a relative path, an
// absolute path or a link.
func TestO3sKeepsContentFilesInTheFeatureFolder(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "files": [
	  { "name": "config.toml", "target": "/etc/tool/config.toml", "contentFile": "../config.toml", "description": "Tool config" },
	  { "name": "toolrc", "target": "/etc/toolrc", "contentFile": "/etc/toolrc", "description": "Tool defaults" },
	  { "name": "settings.json", "target": "/etc/tool/settings.json", "contentFile": "o3s/settings.json", "description": "Tool settings" } ] }`)
	writeFile(t, root, "src/config.toml", "telemetry = false\n")
	writeFile(t, root, "src/outside/settings.json", `{ "telemetry": false }`)
	// Stop the test when its setup fails
	if err := os.MkdirAll(filepath.Join(root, "src/bad/o3s"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Stop the test when its setup fails
	if err := os.Symlink(filepath.Join(root, "src/outside/settings.json"), filepath.Join(root, "src/bad/o3s/settings.json")); err != nil {
		t.Fatal(err)
	}

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: files[0] needs its contentFile inside the feature folder",
		"src/bad: files[1] needs its contentFile inside the feature folder",
		"src/bad: files[2] needs its contentFile inside the feature folder")
}

// A content file the feature folder lacks is named with its path.
func TestO3sAsksForEachContentFile(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "files": [ { "name": "config.toml", "target": "/etc/tool/config.toml", "contentFile": "o3s/config.toml", "description": "Tool config" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: files[0] needs its contentFile o3s/config.toml in the feature folder")
}

// Each content file is asked to parse in the format its extension names.
func TestO3sParsesEachContentFile(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "files": [
	  { "name": "settings.json", "target": "/etc/tool/settings.json", "contentFile": "o3s/settings.json", "description": "Tool settings" },
	  { "name": "list.json", "target": "/etc/tool/list.json", "contentFile": "o3s/list.json", "description": "Tool list" },
	  { "name": "config.toml", "target": "/etc/tool/config.toml", "contentFile": "o3s/config.toml", "description": "Tool config" },
	  { "name": "toolrc", "target": "/etc/toolrc", "contentFile": "o3s/toolrc", "description": "Tool defaults" } ] }`)
	writeFile(t, root, "src/bad/o3s/settings.json", `{ "telemetry": `)
	writeFile(t, root, "src/bad/o3s/list.json", `[ "telemetry" ]`)
	writeFile(t, root, "src/bad/o3s/config.toml", `telemetry = `)
	writeFile(t, root, "src/bad/o3s/toolrc", ``)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: files[0] needs its contentFile to parse as JSON",
		"src/bad: files[1] needs its contentFile to parse as JSON",
		"src/bad: files[2] needs its contentFile to parse as TOML",
		"src/bad: files[3] needs its contentFile to hold settings")
}

// Every feature of the repository meets the shape.
func TestO3sAcceptsTheRepository(t *testing.T) {
	problems := O3s(load(t, filepath.Join("..", "..")))

	expect(t, problems)
}
