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
	    { "name": "`+fixture.Signin+`", "token": "`+fixture.TokenURL+`", "revoke": "`+fixture.RevokeURL+`",
	      "keys": [ { "url": "`+fixture.KeyURL+`", "field": "`+fixture.KeyField+`" } ], "description": "An example account" },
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

// A key beside the lists is named.
func TestO3sNamesAKeyBesideTheLists(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "unphased", `{ "hosts": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems, "src/unphased: hosts sits beside the sections build, run, job, oauth, env, files and keys")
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

// Each binding is asked for an env name and known sites, methods, paths and helpers, with its end
// left to the user.
func TestO3sChecksEachSecretBinding(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "run": [
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "inject": ["header"] } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "`+fixture.Secret+`" } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "example_token", "inject": ["header"] } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": ["cookie", "header:", "header:x-example-key"] } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": "header" } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": ["cert", "header"] } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": ["header"], "methods": ["get"], "paths": ["/v1/items?page=1", "v1/**", "/v1/a**"] } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": ["header"], "helper": ["git", "cargo"] } ] },
	  { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [ { "name": "`+fixture.Secret+`", "inject": ["header"], "expires": "2026-01-01T00:00:00Z" } ] } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: run[0].secrets[0] needs a name",
		"src/bad: run[1].secrets[0] needs a inject",
		"src/bad: run[2].secrets[0].name is example_token, want an uppercase env name",
		"src/bad: run[3].secrets[0].inject holds cookie, want header, header:<Name> in canonical form, query, body or cert",
		"src/bad: run[3].secrets[0].inject holds header:, want header, header:<Name> in canonical form, query, body or cert",
		"src/bad: run[3].secrets[0].inject holds header:x-example-key, want header, header:<Name> in canonical form, query, body or cert",
		"src/bad: run[4].secrets[0].inject must be a list of texts",
		"src/bad: run[5].secrets[0].inject holds cert beside other sites, want cert alone",
		"src/bad: run[6].secrets[0].methods holds get, want an HTTP method in upper case like GET",
		"src/bad: run[6].secrets[0].paths holds /v1/items?page=1, want a path like /v4/** with ** as a whole segment and the query left out",
		"src/bad: run[6].secrets[0].paths holds v1/**, want a path like /v4/** with ** as a whole segment and the query left out",
		"src/bad: run[6].secrets[0].paths holds /v1/a**, want a path like /v4/** with ** as a whole segment and the query left out",
		"src/bad: run[7].secrets[0].helper holds cargo, want docker, git, npm or pip",
		"src/bad: run[8].secrets[0] sets expires, which the user sets on the host")
}

// Each sign-in is asked for its fields, an env name, HTTPS endpoints on port 443 with a path alone,
// a boolean standins, and no other key.
func TestO3sChecksEachSignIn(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Signin+`_0", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_2", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_3", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_4", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_5", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_6", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_7", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_8", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [
	    { "name": "`+fixture.Signin+`_0", "token": "`+fixture.TokenURL+`" },
	    { "name": "example_signin", "token": "`+fixture.TokenURL+`", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_2", "token": "http://`+fixture.Host+`/oauth/token", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_3", "token": "https://`+fixture.Host+`:8443/oauth/token", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_4", "token": "`+fixture.TokenURL+`?grant=code", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_5", "token": "`+fixture.TokenURL+`", "revoke": "https://`+fixture.Host+`:8443/oauth/revoke", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_6", "token": "`+fixture.TokenURL+`", "standins": "no", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_7", "token": "`+fixture.TokenURL+`", "passthrough": true, "scope": "read", "description": "An example account" },
	    { "name": "`+fixture.Signin+`_8", "token": "`+fixture.TokenURL+`", "revoke": "", "description": "An example account" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: oauth[0] needs a description",
		"src/bad: oauth[1].name is example_signin, want an uppercase env name",
		"src/bad: oauth[2].token is http://"+fixture.Host+"/oauth/token, want an https address on port 443 with a path and neither query nor fragment",
		"src/bad: oauth[3].token is https://"+fixture.Host+":8443/oauth/token, want an https address on port 443 with a path and neither query nor fragment",
		"src/bad: oauth[4].token is "+fixture.TokenURL+"?grant=code, want an https address on port 443 with a path and neither query nor fragment",
		"src/bad: oauth[5].revoke is https://"+fixture.Host+":8443/oauth/revoke, want an https address on port 443 with a path and neither query nor fragment",
		"src/bad: oauth[6].standins must be a boolean",
		"src/bad: oauth[7] carries passthrough beside name, token, revoke, standins, keys and description",
		"src/bad: oauth[7] carries scope beside name, token, revoke, standins, keys and description",
		"src/bad: oauth[8].revoke is , want an https address on port 443 with a path and neither query nor fragment")
}

// Each key endpoint of a sign-in is asked for a list of objects that each carry an HTTPS url on
// port 443 with a path alone, a field of one top-level name, and no other key.
func TestO3sChecksEachKeyEndpoint(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{
	  "run": [ { "name": "`+fixture.Host+`", "ports": [443], "description": "Downloads", "secrets": [
	    { "name": "`+fixture.Signin+`_0", "inject": ["header:Authorization"] },
	    { "name": "`+fixture.Signin+`_1", "inject": ["header:Authorization"] } ] } ],
	  "oauth": [
	    { "name": "`+fixture.Signin+`_0", "token": "`+fixture.TokenURL+`", "keys": { "url": "`+fixture.KeyURL+`" }, "description": "An example account" },
	    { "name": "`+fixture.Signin+`_1", "token": "`+fixture.TokenURL+`", "description": "An example account", "keys": [
	      "`+fixture.KeyURL+`",
	      { "field": "`+fixture.KeyField+`" },
	      { "url": "`+fixture.KeyURL+`" },
	      { "url": "`+fixture.KeyURL+`", "field": "`+fixture.KeyField+`", "method": "POST" },
	      { "url": "http://`+fixture.Host+`/oauth/keys", "field": "`+fixture.KeyField+`" },
	      { "url": "`+fixture.KeyURL+`?scope=read", "field": "`+fixture.KeyField+`" },
	      { "url": "`+fixture.KeyURL+`", "field": "data.`+fixture.KeyField+`" } ] } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: oauth[0].keys must be a list",
		"src/bad: oauth[1].keys[0] must be an object with url and field",
		"src/bad: oauth[1].keys[1] needs a url",
		"src/bad: oauth[1].keys[2] needs a field",
		"src/bad: oauth[1].keys[3] carries method beside url and field",
		"src/bad: oauth[1].keys[4].url is http://"+fixture.Host+"/oauth/keys, want an https address on port 443 with a path and neither query nor fragment",
		"src/bad: oauth[1].keys[5].url is "+fixture.KeyURL+"?scope=read, want an https address on port 443 with a path and neither query nor fragment",
		"src/bad: oauth[1].keys[6].field is data."+fixture.KeyField+", want one top-level name of letters, digits, _ and -")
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

// A key of an unknown kind or a name outside lowercase hyphenated words is named.
func TestO3sHoldsKeysToTheirForm(t *testing.T) {
	root := t.TempDir()
	o3sFeature(t, root, "bad", `{ "keys": [ { "name": "`+fixture.Key+`", "kind": "gpg" }, { "name": "Example_Key", "kind": "age" } ] }`)

	problems := O3s(load(t, root))

	expect(t, problems,
		"src/bad: keys[0] has kind gpg, where age and ssh are known",
		"src/bad: keys[1].name is Example_Key, want lowercase words joined by hyphens")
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
