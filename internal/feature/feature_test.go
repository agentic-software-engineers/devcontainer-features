package feature

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile writes a file below the root, with the folders it needs.
func writeFile(t *testing.T, root, name, text string) {
	t.Helper()
	path := filepath.Join(root, name)
	// Stop the test when its setup fails
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	// Stop the test when its setup fails
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Encoding a decoded document gives back its text, with its key order and number spelling.
func TestEncodeKeepsTheDocument(t *testing.T) {
	text := "{\n  \"id\": \"tool\",\n  \"version\": \"1.0.0\",\n  \"options\": {\n    \"ports\": [\n      80,\n      1.50\n    ],\n    \"on\": true,\n    \"off\": null,\n    \"note\": \"a < b & c\"\n  },\n  \"empty\": [],\n  \"none\": {}\n}\n"

	doc, err := Decode([]byte(text))
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(doc)

	// Report a result that differs from the expected one
	if err != nil || string(out) != text {
		t.Errorf("Encode = %q, %v\nwant %q", out, err, text)
	}
}

// Every feature in the repository encodes back to the text it holds.
func TestEncodeKeepsEveryFeatureOfTheRepository(t *testing.T) {
	features, err := Load(filepath.Join("..", ".."))
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}

	// Encode each feature of the repository
	for _, f := range features {
		out, err := Encode(f.Metadata)

		// Compare each feature's encoding with its file
		if err != nil || string(out) != string(f.Raw) {
			t.Errorf("%s encodes to a different text", f.Path)
		}
	}
}

// Load reads each feature below src in name order, with its folder and metadata.
func TestLoadReadsEachFeatureInOrder(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "src/second/devcontainer-feature.json", `{ "id": "second" }`)
	writeFile(t, root, "src/first/devcontainer-feature.json", `{ "id": "first" }`)

	features, err := Load(root)

	// Stop the test when its setup fails
	if err != nil || len(features) != 2 || features[0].Name != "first" || features[1].Name != "second" {
		t.Fatalf("Load = %+v, %v, want first and second", features, err)
	}
	// Report a result that differs from the expected one
	if id, _ := features[0].Metadata.Get("id"); id != "first" {
		t.Errorf("id = %v, want first", id)
	}
}

// Sources tells a script that sources a shared script apart from one that runs on its own.
func TestSourcesReadsTheScript(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "src/tool/devcontainer-feature.json", `{ "id": "tool" }`)
	writeFile(t, root, "src/tool/install.sh", "#!/bin/sh\n. \"$(dirname \"$0\")/lib.sh\"\n")
	writeFile(t, root, "src/tool/init.sh", "#!/bin/sh\necho init\n")
	features, err := Load(root)
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}

	install := features[0].Sources("install.sh", "lib.sh")
	initHook := features[0].Sources("init.sh", "hook.sh")

	// Report a result that differs from the expected one
	if !install || initHook {
		t.Errorf("Sources = %v, %v, want true, false", install, initHook)
	}
}

// Get and Set read and write a value along a path of keys, adding the objects the path needs.
func TestGetAndSetFollowAPath(t *testing.T) {
	doc, err := Decode([]byte(`{ "id": "tool" }`))
	// Stop the test when its setup fails
	if err != nil {
		t.Fatal(err)
	}

	doc.Set([]any{"one"}, "customizations", "o3s", "build")
	value, ok := doc.Get("customizations", "o3s", "build")

	// Report a result that differs from the expected one
	if list, isList := value.([]any); !ok || !isList || len(list) != 1 || list[0] != "one" {
		t.Errorf("Get = %v, %v, want [one]", value, ok)
	}
}

// A key an object holds twice is named.
func TestDecodeNamesAKeyHeldTwice(t *testing.T) {
	text := `{ "id": "tool", "options": { "on": true, "on": false } }`

	_, err := Decode([]byte(text))

	// Report a result that differs from the expected one
	if err == nil || err.Error() != `the object holds the key "on" twice` {
		t.Errorf("Decode error = %v, want the key named", err)
	}
}
