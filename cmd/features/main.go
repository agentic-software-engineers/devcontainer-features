// Command features checks the repository's features and keeps their generated parts current.
//
//	go run ./cmd/features check [root]   name every problem, and exit 1 when there is one
//	go run ./cmd/features sync [root]    write the shared script copies and the apt hosts
//	go run ./cmd/features digests [-write] [root]
//	                                     compare the committed release digests with GitHub's, with
//	                                     $GITHUB_TOKEN when set, and write GitHub's with -write
//	go run ./cmd/features extensions [-accepted file] [-on-command id,...] <logs> <id>...
//	                                     check a VS Code server's logs for the named extensions
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/agentic-software-engineers/devcontainer-features/internal/check"
	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run carries out one command on the repository at the given root, or the working directory, and
// returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	// Hand the extension check its own arguments
	if len(args) > 0 && args[0] == "extensions" {
		return runExtensions(args[1:], stdout, stderr)
	}
	// Hand the digest comparison its own arguments
	if len(args) > 0 && args[0] == "digests" {
		return runDigests(args[1:], stdout, stderr)
	}
	// Take the command and an optional root
	if len(args) < 1 || len(args) > 2 || args[0] != "check" && args[0] != "sync" {
		fmt.Fprintln(stderr, "usage: features check|sync [root] | digests [-write] [root] | extensions [-accepted file] [-on-command id,...] <logs> <id>...")
		return 2
	}
	root := "."
	// Take the root the command names, or the working directory
	if len(args) == 2 {
		root = args[1]
	}

	features, err := feature.Load(root)
	// Name the error and stop with status 1
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	hosts, err := check.ReadAptHosts(root)
	// Name the error and stop with status 1
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	copies, problems := check.Copies(features)

	// Write the generated parts in sync mode
	if args[0] == "sync" {
		// Name the error and stop with status 1
		if err := check.SyncCopies(root, copies); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		// Name the error and stop with status 1
		if err := check.SyncAptHosts(features, hosts); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "%d copies and the apt hosts synced\n", len(copies))
		return 0
	}

	aptProblems, err := check.AptHosts(features, hosts)
	// Name the error and stop with status 1
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	renovateProblems, err := check.Renovate(root)
	// Name the error and stop with status 1
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	digestProblems, err := check.Digests(features)
	// Name the error and stop with status 1
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	problems = append(problems, check.Drift(root, copies)...)
	problems = append(problems, digestProblems...)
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

// runDigests compares the committed release digests with the ones GitHub records, at the API that
// $GITHUB_API_URL names or GitHub's own, and writes GitHub's over the committed ones with -write.
func runDigests(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("digests", flag.ContinueOnError)
	flags.SetOutput(stderr)
	write := flags.Bool("write", false, "write GitHub's digests over the committed ones")
	// Report flag errors as a usage error, after the flag set names them
	if err := flags.Parse(args); err != nil || flags.NArg() > 1 {
		fmt.Fprintln(stderr, "usage: features digests [-write] [root]")
		return 2
	}
	root := "."
	// Take the root when one is given
	if flags.NArg() == 1 {
		root = flags.Arg(0)
	}
	base := os.Getenv("GITHUB_API_URL")
	// Reach GitHub's own API by default
	if base == "" {
		base = "https://api.github.com"
	}
	features, err := feature.Load(root)
	// Name the error and stop with status 1
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	problems, err := check.RemoteDigests(features, base, os.Getenv("GITHUB_TOKEN"), *write)
	// Name the error and stop with status 1
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	// Name each problem
	for _, problem := range problems {
		fmt.Fprintln(stderr, problem)
	}
	// Exit 1 when a digest differs or is missing
	if len(problems) > 0 {
		return 1
	}
	fmt.Fprintln(stdout, "release digests match GitHub's")
	return 0
}

// runExtensions checks a VS Code server's logs for the extensions a start activates, given after the
// logs folder, and the ones that start on a command.
func runExtensions(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("extensions", flag.ContinueOnError)
	flags.SetOutput(stderr)
	acceptedFile := flags.String("accepted", "", "the file of error lines the feature accepts")
	onCommand := flags.String("on-command", "", "the comma-separated extensions that start on a command")
	// Hand flag errors back as a usage error, after the flag set names them
	if err := flags.Parse(args); err != nil {
		return 2
	}
	// Ask for the logs folder
	if flags.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: features extensions [-accepted file] [-on-command id,...] <logs> <id>...")
		return 2
	}

	var accepted []check.Accepted
	// Read the accepted lines when the feature lists any
	if *acceptedFile != "" {
		var err error
		accepted, err = check.ReadAccepted(*acceptedFile)
		// Name the file's problems and stop before the logs
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	started := flags.Args()[1:]
	var commands []string
	// Split the extensions that start on a command
	if *onCommand != "" {
		commands = strings.Split(*onCommand, ",")
	}

	problems := check.Extensions(flags.Arg(0), started, commands, accepted)
	// Name each problem
	for _, problem := range problems {
		fmt.Fprintln(stderr, problem)
	}
	fmt.Fprintf(stdout, "%d extensions checked\n", len(started)+len(commands))
	// Exit 1 when an extension has a problem
	if len(problems) > 0 {
		return 1
	}
	return 0
}
