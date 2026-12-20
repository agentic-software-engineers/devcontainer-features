// Command features checks the repository's features and keeps their generated parts current.
//
//	go run ./cmd/features check [root]   name every problem, and exit 1 when there is one
//	go run ./cmd/features sync [root]    write the shared script copies and the apt hosts
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/agentic-software-engineers/devcontainer-features/internal/check"
	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run carries out one command on the repository at the given root, or the working directory, and
// returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	// Take the command and an optional root
	if len(args) < 1 || len(args) > 2 || args[0] != "check" && args[0] != "sync" {
		fmt.Fprintln(stderr, "usage: features check|sync [root]")
		return 2
	}
	root := "."
	if len(args) == 2 {
		root = args[1]
	}

	features, err := feature.Load(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	hosts, err := check.ReadAptHosts(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	copies, problems := check.Copies(features)

	// Write the generated parts in sync mode
	if args[0] == "sync" {
		if err := check.SyncCopies(root, copies); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := check.SyncAptHosts(features, hosts); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "%d copies and the apt hosts synced\n", len(copies))
		return 0
	}

	aptProblems, err := check.AptHosts(features, hosts)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	renovateProblems, err := check.Renovate(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	problems = append(problems, check.Drift(root, copies)...)
	problems = append(problems, aptProblems...)
	problems = append(problems, check.O3s(features)...)
	problems = append(problems, check.Readme(root, features)...)
	problems = append(problems, renovateProblems...)
	// Name each problem
	for _, problem := range problems {
		fmt.Fprintln(stderr, problem)
	}
	fmt.Fprintf(stdout, "%d features and %d copies checked\n", len(features), len(copies))
	// Exit 1 when the repository has a problem
	if len(problems) > 0 {
		return 1
	}
	return 0
}
