package check

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agentic-software-engineers/devcontainer-features/internal/fixture"
)

const (
	// sumA and sumB are two well-formed sha256 digests.
	sumA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	sumB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

// asset is a release download of the fixture repository at v1.2.3.
var asset = "https://github.com/" + fixture.Owner + "/tool/releases/download/v1.2.3/tool-linux-amd64.tar.gz"

// digestsFeature writes a feature that pins the given default, falls back to the given version in
// its install script, declares GitHub digests of the fixture owner's tool, and commits the given digests.
func digestsFeature(t *testing.T, root, pinned, fallback, digests string) {
	t.Helper()
	writeFile(t, root, "src/tool/devcontainer-feature.json",
		`{"id": "tool", "options": {"version": {"type": "string", "default": "`+pinned+`"}}}`)
	writeFile(t, root, "src/tool/install.sh",
		"VERSION=\"$(option VERSION "+fallback+")\"\nresolve_version() {\n  digests=\"github "+fixture.Owner+"/tool\"\n}\n")
	// Commit the digests file when the case has one
	if digests != "" {
		writeFile(t, root, "src/tool/digests.txt", digests)
	}
}

// A feature whose digests, script and default agree passes.
func TestDigestsAcceptsAPinnedRelease(t *testing.T) {
	root := t.TempDir()
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// A feature that declares GitHub digests asks for the file of its pinned release.
func TestDigestsAsksForTheFile(t *testing.T) {
	root := t.TempDir()
	digestsFeature(t, root, "1.2.3", "1.2.3", "")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, "src/tool: needs digests.txt with the digests of its pinned release")
}

// A digest of another release, a line outside the form and a fallback of another version are named.
func TestDigestsHoldsEachLineToThePinnedRelease(t *testing.T) {
	root := t.TempDir()
	older := strings.Replace(asset, "v1.2.3", "v1.2.2", 1)
	digestsFeature(t, root, "1.2.3", "1.2.2", sumA+"  "+older+"\nnot a digest\n")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems,
		"src/tool/install.sh: needs option VERSION 1.2.3, the default its metadata pins",
		`src/tool/digests.txt:2: needs "<sha256>  https://github.com/<owner>/<repo>/releases/download/<tag>/<asset>"`,
		"src/tool/digests.txt: "+older+" needs the pinned release 1.2.3 or a release its tests request")
}

// testsRequest writes the feature's test scenarios, one for each requested version.
func testsRequest(t *testing.T, root string, versions ...string) {
	t.Helper()
	var scenarios []string
	// Write one scenario for each requested version
	for i, v := range versions {
		scenarios = append(scenarios, fmt.Sprintf(`"case_%d": {"features": {"tool": {"version": %q}}}`, i, v))
	}
	writeFile(t, root, "test/tool/scenarios.json", "{"+strings.Join(scenarios, ", ")+"}")
}

// A digest of a release a test requests by its exact version passes beside the pinned release.
func TestDigestsAcceptsAnExactReleaseATestRequests(t *testing.T) {
	root := t.TempDir()
	older := strings.Replace(asset, "v1.2.3", "v1.2.2", 1)
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n"+sumB+"  "+older+"\n")
	testsRequest(t, root, "1.2.2", "latest")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// A digest of a release in a line a test requests passes beside the pinned release.
func TestDigestsAcceptsAReleaseInALineATestRequests(t *testing.T) {
	root := t.TempDir()
	line := strings.Replace(asset, "v1.2.3", "v1.1.4", 1)
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n"+sumB+"  "+line+"\n")
	testsRequest(t, root, "1.1")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// A release a test requests asks for its digests, by its exact version or within its line.
func TestDigestsAsksForTheReleasesTestsRequest(t *testing.T) {
	root := t.TempDir()
	other := strings.Replace(asset, "v1.2.3", "v1.11.0", 1)
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n"+sumB+"  "+other+"\n")
	testsRequest(t, root, "1.2.2", "1.1")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems,
		"src/tool/digests.txt: "+other+" needs the pinned release 1.2.3 or a release its tests request",
		"src/tool/digests.txt: needs the digests of a release in the 1.1 line, which test/tool/scenarios.json requests",
		"src/tool/digests.txt: needs the digests of 1.2.2, which test/tool/scenarios.json requests")
}

// A further download's digest holds to the release its install script pins.
func TestDigestsHoldsAFurtherDownloadToItsPin(t *testing.T) {
	root := t.TempDir()
	helper := "https://github.com/" + fixture.Owner + "/helper/releases/download/v0.4.0/helper-linux-amd64.tar.gz"
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n"+sumB+"  "+helper+"\n")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, `src/tool/digests.txt: `+helper+` needs its release "v0.4.0" pinned in install.sh`)

	writeFile(t, root, "src/tool/install.sh",
		"VERSION=\"$(option VERSION 1.2.3)\"\nHELPER_VERSION=\"v0.4.0\"\nresolve_version() {\n  digests=\"github "+fixture.Owner+"/tool\"\n}\n")
	problems, err = Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// An asset name that carries another version than its release is named.
func TestDigestsHoldsTheAssetToItsRelease(t *testing.T) {
	root := t.TempDir()
	stale := "https://github.com/" + fixture.Owner + "/tool/releases/download/v1.2.3/tool-1.2.2-linux-amd64.tar.gz"
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+stale+"\n")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, "src/tool/digests.txt: "+stale+" needs the asset of its release v1.2.3")
}

// A digests file beside a script that verifies another way asks for the declaration.
func TestDigestsAsksForTheDeclaration(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "src/tool/devcontainer-feature.json", `{"id": "tool"}`)
	writeFile(t, root, "src/tool/install.sh", "unverified=\"HTTPS\"\n")
	writeFile(t, root, "src/tool/digests.txt", sumA+"  "+asset+"\n")

	problems, err := Digests(load(t, root))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, `src/tool/digests.txt: needs digests="github <owner>/<repo>" in install.sh`)
}

// releaseAPI serves the fixture release with the given digest for its asset.
func releaseAPI(t *testing.T, digest string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Answer the fixture release alone
		if r.URL.Path != "/repos/"+fixture.Owner+"/tool/releases/tags/v1.2.3" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"assets": [{"browser_download_url": "` + asset + `", "digest": ` + digest + `}]}`))
	}))
	t.Cleanup(server.Close)
	return server
}

// A committed digest that matches GitHub's passes.
func TestRemoteDigestsAcceptsGitHubsDigest(t *testing.T) {
	root := t.TempDir()
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n")
	server := releaseAPI(t, `"sha256:`+sumA+`"`)

	problems, err := RemoteDigests(load(t, root), server.URL, "", false)

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

// A committed digest that differs from GitHub's is named, and written over with write set.
func TestRemoteDigestsNamesAndWritesADifferentDigest(t *testing.T) {
	root := t.TempDir()
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n")
	server := releaseAPI(t, `"sha256:`+sumB+`"`)

	problems, err := RemoteDigests(load(t, root), server.URL, "", false)

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, "src/tool/digests.txt: "+asset+" has the sha256 "+sumB+" on GitHub, run `go run ./cmd/features digests -write`")

	problems, err = RemoteDigests(load(t, root), server.URL, "", true)

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
	data, err := os.ReadFile(filepath.Join(root, "src/tool/digests.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != sumB+"  "+asset+"\n" {
		t.Errorf("digests.txt = %q", got)
	}
}

// An asset whose digest GitHub leaves unrecorded is named.
func TestRemoteDigestsNamesAnAssetWithoutADigest(t *testing.T) {
	root := t.TempDir()
	digestsFeature(t, root, "1.2.3", "1.2.3", sumA+"  "+asset+"\n")
	server := releaseAPI(t, "null")

	problems, err := RemoteDigests(load(t, root), server.URL, "", false)

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems, "src/tool/digests.txt: GitHub records no sha256 for "+asset)
}

// The repository's digests agree with its scripts and pinned defaults.
func TestDigestsAcceptsTheRepository(t *testing.T) {
	problems, err := Digests(load(t, filepath.Join("..", "..")))

	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}
