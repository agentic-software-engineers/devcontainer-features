package check

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// RenovateFile holds the Renovate configuration, whose custom managers keep the pinned versions current.
const RenovateFile = ".github/renovate.json"

// manager is the part of a Renovate custom manager that decides which files it reads and what it finds.
type manager struct {
	Description         string   `json:"description"`
	DepNameTemplate     string   `json:"depNameTemplate"`
	ManagerFilePatterns []string `json:"managerFilePatterns"`
	MatchStrings        []string `json:"matchStrings"`
}

// Renovate asks every custom manager to reach each file it names: each file pattern matches a file
// of the repository, and each matching file holds a match for one of the manager's match strings.
// A pin the manager reads stays current with every update it proposes.
func Renovate(root string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(root, RenovateFile))
	// Hand back a Renovate config that fails to read
	if err != nil {
		return nil, err
	}
	var config struct {
		CustomManagers []manager `json:"customManagers"`
	}
	// Hand the error back with what it concerns
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("%s: %w", RenovateFile, err)
	}
	files, err := repositoryFiles(root)
	// Hand back a repository that fails to list
	if err != nil {
		return nil, err
	}

	var problems []string
	// Check each manager on its own
	for i, m := range config.CustomManagers {
		problems = append(problems, managerProblems(root, files, i, m)...)
	}
	return problems, nil
}

// managerProblems asks each file pattern of a manager for a file, and each file it matches for a
// match of its match strings.
func managerProblems(root string, files []string, index int, m manager) []string {
	name := fmt.Sprintf("%s: customManagers[%d] (%s)", RenovateFile, index, managerName(m))
	var problems []string

	var matchStrings []*regexp.Regexp
	// Compile each match string, which Renovate reads as a regular expression over the whole file
	for j, text := range m.MatchStrings {
		re, err := regexp.Compile(text)
		// Name a match string outside the regular expressions the check reads
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: matchStrings[%d] needs a regular expression the check reads: %v", name, j, err))
			continue
		}
		matchStrings = append(matchStrings, re)
	}

	// Read each file pattern
	for j, pattern := range m.ManagerFilePatterns {
		re, err := filePattern(pattern)
		// Name a pattern outside the /regex/ form
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: managerFilePatterns[%d] %v", name, j, err))
			continue
		}
		matched := 0
		// Ask each file the pattern names for a match
		for _, file := range files {
			// Take the files the pattern names
			if !re.MatchString(file) {
				continue
			}
			matched++
			// Ask the file for a match of the manager
			if !anyMatch(filepath.Join(root, file), matchStrings) {
				problems = append(problems, file+": needs a line the matchStrings of "+managerName(m)+" read, so Renovate updates its pin")
			}
		}
		// Ask the pattern for a file
		if matched == 0 {
			problems = append(problems, fmt.Sprintf("%s: managerFilePatterns[%d] needs a file to match", name, j))
		}
	}
	return problems
}

// managerName names a manager by the dependency it tracks, or by its description.
func managerName(m manager) string {
	// Prefer the dependency's name
	if m.DepNameTemplate != "" {
		return m.DepNameTemplate
	}
	return m.Description
}

// filePattern reads a file pattern in Renovate's /regex/ form.
func filePattern(pattern string) (*regexp.Regexp, error) {
	// Take the regular expression between the slashes
	if len(pattern) < 2 || !strings.HasPrefix(pattern, "/") || !strings.HasSuffix(pattern, "/") {
		return nil, fmt.Errorf("needs the /regex/ form")
	}
	return regexp.Compile(pattern[1 : len(pattern)-1])
}

// anyMatch reports whether a file's text holds a match for one of the regular expressions.
func anyMatch(path string, matchStrings []*regexp.Regexp) bool {
	data, err := os.ReadFile(path)
	// Count a file that fails to read as one without a match
	if err != nil {
		return false
	}
	// Try each match string
	for _, re := range matchStrings {
		// Take the first match string that finds a match
		if re.Match(data) {
			return true
		}
	}
	return false
}

// repositoryFiles lists the files below the root as slash-separated paths, leaving out the folders
// that hold git's data and installed packages.
func repositoryFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		// Hand back a folder entry that fails to read
		if err != nil {
			return err
		}
		// Step over the folders of git's data and installed packages
		if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == "node_modules") {
			return filepath.SkipDir
		}
		// Collect each regular file by its path from the root
		if entry.Type().IsRegular() {
			rel, err := filepath.Rel(root, path)
			// Hand back a path that fails to resolve against the root
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	return files, err
}
