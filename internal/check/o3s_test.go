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

// Metadata in the documented shape passes, with secret bindings, sign-ins, keys and content files
// in JSON, TOML and any other format.
func TestO3sAcceptsTheDocumentedShape(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "good", `{
	  "build": [ { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Release downloads" } ],
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Secret+`", "inject": ["header:`+fixture.Header+`", "query", "body"], "methods": ["GET", "POST"], "paths": ["/v1/*/items", "/v2/**"] } ] },
	    { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Git over HTTPS", "secrets": [
	    { "name": "`+fixture.Secret+`", "inject": ["header:Authorization"], "helper": ["git"] },
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_CHECKED", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [
	    { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`", "revoke": "`+fixture.RevokeURL+`", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_CHECKED", "token": "`+fixture.TokenURL+`", "standins": false, "description": "An example account with checked tokens" } ],
	  "job": [ { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Uploads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": ["cert"] } ] } ],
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

// Each place the section leaves the schema is named by where it sits, with the rule it misses.
func TestO3sNamesEachPlaceTheSchemaTurnsAway(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "hosts": [],
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "secret": "`+fixture.Secret+`" } ],
	  "files": [ { "name": "config.toml", "target": "${stateDir}/config.toml", "contentFile": "o3s/config.toml", "description": "Tool config" } ],
	  "keys": [ { "name": "`+fixture.Key+`", "kind": "gpg" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: files[0].target: '${stateDir}/config.toml' does not match pattern '^/'",
		"src/bad: files[0].target: takes a form the schema turns away",
		"src/bad: keys[0].kind: value must be one of 'age', 'ssh'",
		"src/bad: o3s carries hosts, which the schema leaves out",
		"src/bad: run[0] carries secret, which the schema leaves out",
		"src/bad: run[0]: missing property 'description'")
}

// A field that misses its rule is named alone, without the fields beside it that the rule covers.
func TestO3sNamesTheFieldThatMissesItsRule(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "run": [ { "name": "`+fixture.Host+`", "ports": [], "description": "Downloads", "secrets": [
	  { "name": "`+fixture.Secret+`", "inject": ["cert", "header"] } ] } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: run[0].ports: minItems: got 0, want 1",
		"src/bad: run[0].secrets[0].inject: maxItems: got 2, want 1")
}

// An unknown field is named beside each nested field that misses its rule.
func TestO3sNamesAnUnknownFieldBesideANestedField(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "extra": true, "secrets": [
	  { "name": "`+fixture.Secret+`", "expires": "2026-01-01T00:00:00Z" },
	  { "name": "`+fixture.Signin+`", "expires": "2026-01-01T00:00:00Z" } ] } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: run[0] carries extra, which the schema leaves out",
		"src/bad: run[0].secrets[0] carries expires, which the schema leaves out",
		"src/bad: run[0].secrets[1] carries expires, which the schema leaves out")
}

// The rules across entries read a section in the schema's shape, so the schema's problems come first.
func TestO3sReadsTheEntriesOfASectionInShape(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	  { "name": "`+fixture.Secret+`" },
	  { "name": "`+fixture.Secret+`", "methods": ["get"] } ] } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: run[0].secrets[1].methods[0]: 'get' does not match pattern '^[A-Z]+(-[A-Z]+)*$'")
}

// A secret bound twice on one host is named, so each host holds one binding per secret.
func TestO3sHoldsOneBindingPerSecret(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Secret+`", "inject": ["header"] },
	    { "name": "`+fixture.Secret+`", "inject": ["query"] } ] } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: run[0].secrets[1] binds "+fixture.Secret+" a second time, want one binding per secret on a host")
}

// A second sign-in under one name is named, so each name stands for one sign-in.
func TestO3sHoldsOneSignInPerName(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [
	    { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`", "description": "An example account" },
	    { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`", "description": "Another example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: oauth[1] names "+fixture.Signin+" a second time, want one sign-in per name")
}

// A sign-in bound outside the headers is named, as its tokens travel in headers alone.
func TestO3sKeepsSignInsInHeaders(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization", "body", "query"] } ] } ],
	  "oauth": [ { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`", "description": "An example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: run[0].secrets[0] puts sign-in "+fixture.Signin+" in body, want a header",
		"src/bad: run[0].secrets[0] puts sign-in "+fixture.Signin+" in query, want a header")
}

// A sign-in that no run host binds is named, as its tokens reach the hosts through run bindings.
func TestO3sAsksForARunBindingOfEachSignIn(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "build": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Release downloads", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] } ] } ],
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Secret+`", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [ { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`", "description": "An example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: oauth[0] names "+fixture.Signin+", which needs a binding in the secrets of a run host")
}

// A sign-in passes with its token host outside the run hosts, as the sign-in itself reaches it.
func TestO3sReachesTheTokenHostThroughTheSignIn(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "good", `{
	  "run": [ { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [ { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`", "description": "An example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems)
}

// A key endpoint passes on a run host that binds its sign-in, which carries the sign-in to it.
func TestO3sPlacesKeyEndpointsOnARunHostOfTheSignIn(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "good", `{
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [ { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`",
	    "keys": [ { "url": "`+fixture.KeyURL+`", "field": "`+fixture.KeyField+`" } ], "description": "An example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems)
}

// A key endpoint on a host that binds its sign-in only outside the run is named, as the key reaches
// the cage through the sign-in's run binding.
func TestO3sNamesAKeyEndpointBesideTheSignInsRunHosts(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "build": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Release downloads", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] } ] } ],
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Secret+`", "inject": ["header:Authorization"] } ] },
	    { "name": "`+fixture.OtherHost+`", "ports": [443], "description": "Git over HTTPS", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [ { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`",
	    "keys": [ { "url": "`+fixture.KeyURL+`", "field": "`+fixture.KeyField+`" } ], "description": "An example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: key endpoint "+fixture.KeyURL+" of sign-in "+fixture.Signin+" is on "+fixture.Host+", which binds no "+fixture.Signin+" on port 443 while the cage runs")
}

// A key endpoint on a run host that binds its sign-in on another port alone is named, as o3s reaches
// key endpoints on the token port.
func TestO3sNamesAKeyEndpointOnARunHostBesideTheTokenPort(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "run": [ { "name": "`+fixture.Host+`", "ports": [8443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Signin+`", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [ { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`",
	    "keys": [ { "url": "`+fixture.KeyURL+`", "field": "`+fixture.KeyField+`" } ], "description": "An example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/bad: key endpoint "+fixture.KeyURL+" of sign-in "+fixture.Signin+" is on "+fixture.Host+", which binds no "+fixture.Signin+" on port 443 while the cage runs")
}

// A content file whose link leads outside the feature folder is named.
func TestO3sKeepsContentFilesInTheFeatureFolder(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "files": [ { "name": "settings.json", "target": "/etc/tool/settings.json", "contentFile": "o3s/settings.json", "description": "Tool settings" } ] }`)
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

	expect(t, problems, "src/bad: files[0] needs its contentFile inside the feature folder")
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
