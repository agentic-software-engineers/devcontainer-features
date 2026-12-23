package check

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// DigestsFile is the file of digests a feature commits for its pinned release and the releases its
// tests request, as the library names it.
const DigestsFile = "digests.txt"

var (
	// digestsSource matches the install script's declaration of GitHub as its digest source.
	digestsSource = regexp.MustCompile(`(?m)^\s*digests="github ([^/\s"]+/[^/\s"]+)"`)
	// versionFallback matches the install script's fallback for the version option.
	versionFallback = regexp.MustCompile(`option VERSION ([^)\s]+)\)`)
	// releaseLine matches a requested release line, a major or major.minor version, as the library reads it.
	releaseLine = regexp.MustCompile(`^\d+(\.\d+)?$`)
	// assetVersion matches a version number inside an asset name.
	assetVersion = regexp.MustCompile(`\d+\.\d+\.\d+`)
	// digestLine matches one committed digest: the sha256, two spaces, and the release download.
	digestLine = regexp.MustCompile(`^([a-f0-9]{64})  https://github\.com/([^/\s]+/[^/\s]+)/releases/download/([^/\s]+)/(\S+)$`)
)

// Digest is one committed digest of a release download.
type Digest struct {
	// Sum is the sha256 in hex.
	Sum string
	// Repo is the GitHub repository that publishes the release, as owner/name.
	Repo string
	// Tag is the release tag.
	Tag string
	// Asset is the download's file name.
	Asset string
	// URL is the release download.
	URL string
}

// ReadDigests reads a feature's committed digests, and names each line outside the form.
func ReadDigests(f feature.Feature) ([]Digest, []string, error) {
	data, err := os.ReadFile(filepath.Join(f.Dir, DigestsFile))
	// Hand back a digests file that fails to read
	if err != nil {
		return nil, nil, err
	}
	var digests []Digest
	var problems []string
	scanner := bufio.NewScanner(bytes.NewReader(data))
	// Read each line as one digest
	for line := 1; scanner.Scan(); line++ {
		m := digestLine.FindStringSubmatch(scanner.Text())
		// Name a line outside the "sha256  url" form
		if m == nil {
			problems = append(problems, fmt.Sprintf("src/%s/%s:%d: needs \"<sha256>  https://github.com/<owner>/<repo>/releases/download/<tag>/<asset>\"", f.Name, DigestsFile, line))
			continue
		}
		digests = append(digests, Digest{Sum: m[1], Repo: m[2], Tag: m[3], Asset: m[4], URL: strings.SplitN(scanner.Text(), "  ", 2)[1]})
	}
	return digests, problems, scanner.Err()
}

// Digests names each feature whose committed digests disagree with its install script, its pinned
// default and its tests: a digests file for each feature that declares GitHub digests and for no
// other, every line of the declared repository on the default version or on a release a test
// requests, a digest for every release a test requests, every line of a further download on a
// release its install script names, and the script's fallback version equal to the default.
func Digests(features []feature.Feature) ([]string, error) {
	var problems []string
	// Compare each feature's digests with its script and metadata
	for _, f := range features {
		script, err := os.ReadFile(filepath.Join(f.Dir, "install.sh"))
		// Read a missing install script as an empty one
		if err != nil {
			script = nil
		}
		source := digestsSource.FindSubmatch(script)
		_, statErr := os.Stat(filepath.Join(f.Dir, DigestsFile))
		hasFile := statErr == nil
		// Name a digests file and a declaration that come apart
		if source == nil {
			// Ask a feature that keeps a digests file to declare its source
			if hasFile {
				problems = append(problems, fmt.Sprintf("src/%s/%s: needs digests=\"github <owner>/<repo>\" in install.sh", f.Name, DigestsFile))
			}
			continue
		}
		// Ask a feature that declares GitHub digests for the digests of its pinned release
		if !hasFile {
			problems = append(problems, fmt.Sprintf("src/%s: needs %s with the digests of its pinned release", f.Name, DigestsFile))
			continue
		}
		repo := string(source[1])
		value, _ := f.Metadata.Get("options", "version", "default")
		pinned := text(value)
		// Ask for a fallback in the script that matches the metadata's default
		if m := versionFallback.FindSubmatch(script); m == nil || string(m[1]) != pinned {
			problems = append(problems, fmt.Sprintf("src/%s/install.sh: needs option VERSION %s, the default its metadata pins", f.Name, pinned))
		}
		digests, lineProblems, err := ReadDigests(f)
		// Hand back a digests file that fails to read
		if err != nil {
			return nil, err
		}
		problems = append(problems, lineProblems...)
		// Ask for at least one digest
		if len(digests) == 0 && len(lineProblems) == 0 {
			problems = append(problems, fmt.Sprintf("src/%s/%s: needs the digests of the pinned release %s", f.Name, DigestsFile, pinned))
		}
		requests, err := testRequests(f)
		// Hand back test scenarios that fail to read
		if err != nil {
			return nil, err
		}
		// Hold every digest to a release its repository pins or its tests request
		for _, d := range digests {
			// Hold a further download to a release the install script names
			if d.Repo != repo {
				// Name a further release the install script leaves out
				if !strings.Contains(string(script), `"`+d.Tag+`"`) {
					problems = append(problems, fmt.Sprintf("src/%s/%s: %s needs its release %q pinned in install.sh", f.Name, DigestsFile, d.URL, d.Tag))
				}
			} else if v := strings.TrimPrefix(d.Tag, "v"); v != pinned && !anyResolvesTo(requests, v) {
				// Name a digest of another release than the pinned default and the ones the tests request
				problems = append(problems, fmt.Sprintf("src/%s/%s: %s needs the pinned release %s or a release its tests request", f.Name, DigestsFile, d.URL, pinned))
			}
			// Hold each version an asset name carries to its release's version
			for _, v := range assetVersion.FindAllString(d.Asset, -1) {
				// Name an asset that carries another version than its release
				if v != strings.TrimPrefix(d.Tag, "v") {
					problems = append(problems, fmt.Sprintf("src/%s/%s: %s needs the asset of its release %s", f.Name, DigestsFile, d.URL, d.Tag))
				}
			}
		}
		// Ask for the digests of each release a test requests
		for _, request := range requests {
			// Name a request that no digest of the declared repository serves
			if !hasDigestFor(digests, repo, request) {
				problems = append(problems, fmt.Sprintf("src/%s/%s: needs the digests of %s, which test/%s/scenarios.json requests", f.Name, DigestsFile, describeRequest(request), f.Name))
			}
		}
	}
	return problems, nil
}

// testRequests reads the versions the feature's test scenarios request, without a leading v, in
// order and once each. The latest release, which moves on its own, stays out.
func testRequests(f feature.Feature) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(f.Dir, "..", "..", "test", f.Name, "scenarios.json"))
	// Read a feature without test scenarios as one that requests nothing
	if os.IsNotExist(err) {
		return nil, nil
	}
	// Hand back test scenarios that fail to read
	if err != nil {
		return nil, err
	}
	var scenarios map[string]struct {
		Features map[string]map[string]any `json:"features"`
	}
	// Hand the error back with what it concerns
	if err := json.Unmarshal(data, &scenarios); err != nil {
		return nil, fmt.Errorf("test/%s/scenarios.json: %w", f.Name, err)
	}
	seen := map[string]bool{}
	var requests []string
	// Collect the version each scenario requests of the feature
	for _, s := range scenarios {
		version, _ := s.Features[f.Name]["version"].(string)
		version = strings.TrimPrefix(version, "v")
		// Keep each pinned version or release line once
		if version != "" && version != "latest" && !seen[version] {
			seen[version] = true
			requests = append(requests, version)
		}
	}
	sort.Strings(requests)
	return requests, nil
}

// resolvesTo reports whether a test's request resolves to the version: a release line to each
// release in it, and an exact version to itself.
func resolvesTo(request, version string) bool {
	// Read a line as every release whose version continues it
	if releaseLine.MatchString(request) {
		return strings.HasPrefix(version, request+".")
	}
	return version == request
}

// anyResolvesTo reports whether one of the tests' requests resolves to the version.
func anyResolvesTo(requests []string, version string) bool {
	// Try each request
	for _, request := range requests {
		// Take the first request that resolves to the version
		if resolvesTo(request, version) {
			return true
		}
	}
	return false
}

// hasDigestFor reports whether a digest of the repository is on a release a test's request resolves to.
func hasDigestFor(digests []Digest, repo, request string) bool {
	// Try each digest of the declared repository
	for _, d := range digests {
		// Take the first digest on a release the request resolves to
		if d.Repo == repo && resolvesTo(request, strings.TrimPrefix(d.Tag, "v")) {
			return true
		}
	}
	return false
}

// describeRequest names a test's request as a release line or an exact version.
func describeRequest(request string) string {
	// Name a line by the releases in it
	if releaseLine.MatchString(request) {
		return "a release in the " + request + " line"
	}
	return request
}

// releaseAsset is the part of an asset in GitHub's release API that the check reads.
type releaseAsset struct {
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
}

// RemoteDigests compares each committed digest with the one GitHub records for its asset, read
// from the release API at base with the token when one is given, and names each that differs. With
// write set, it writes GitHub's digest over each one that differs.
func RemoteDigests(features []feature.Feature, base, token string, write bool) ([]string, error) {
	var problems []string
	releases := map[string][]releaseAsset{}
	// Compare the digests of each feature that commits them
	for _, f := range features {
		digests, lineProblems, err := ReadDigests(f)
		// Move on past a feature that keeps its digests elsewhere
		if os.IsNotExist(err) {
			continue
		}
		// Hand back a digests file that fails to read
		if err != nil {
			return nil, err
		}
		problems = append(problems, lineProblems...)
		path := filepath.Join(f.Dir, DigestsFile)
		data, err := os.ReadFile(path)
		// Hand back a digests file that fails to read
		if err != nil {
			return nil, err
		}
		updated := string(data)
		// Look up each digest in its release
		for _, d := range digests {
			key := d.Repo + "@" + d.Tag
			assets, seen := releases[key]
			// Read each release from the API once
			if !seen {
				assets, err = fetchRelease(base, token, d.Repo, d.Tag)
				// Hand back a release the API fails to answer
				if err != nil {
					return nil, err
				}
				releases[key] = assets
			}
			remote := ""
			// Find the asset by its download address
			for _, a := range assets {
				// Take the digest of the asset at the committed address
				if a.URL == d.URL {
					remote = strings.TrimPrefix(a.Digest, "sha256:")
				}
			}
			// Name an asset whose sha256 GitHub leaves unrecorded
			if remote == "" {
				problems = append(problems, fmt.Sprintf("src/%s/%s: GitHub records no sha256 for %s", f.Name, DigestsFile, d.URL))
				continue
			}
			// Name or rewrite a committed digest that differs from GitHub's
			if remote != d.Sum {
				// Write GitHub's digest in sync mode, and name the difference otherwise
				if write {
					updated = strings.Replace(updated, d.Sum+"  "+d.URL, remote+"  "+d.URL, 1)
				} else {
					problems = append(problems, fmt.Sprintf("src/%s/%s: %s has the sha256 %s on GitHub, run `go run ./cmd/features digests -write`", f.Name, DigestsFile, d.URL, remote))
				}
			}
		}
		// Write the file when a digest changed
		if updated != string(data) {
			// Hand back a digests file that fails to write
			if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
				return nil, err
			}
		}
	}
	return problems, nil
}

// fetchRelease reads a release's assets from GitHub's API at base, with the token when one is given.
func fetchRelease(base, token, repo, tag string) ([]releaseAsset, error) {
	req, err := http.NewRequest(http.MethodGet, base+"/repos/"+repo+"/releases/tags/"+tag, nil)
	// Hand back a request that fails to build
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	// Send the token when the caller has one
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	// Hand back a release the API fails to answer
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	// Name a release the API answers with an error status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s: GitHub's API answered %s", repo, tag, resp.Status)
	}
	var release struct {
		Assets []releaseAsset `json:"assets"`
	}
	// Hand back an answer that fails to decode
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("%s %s: %w", repo, tag, err)
	}
	return release.Assets, nil
}
