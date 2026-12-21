#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# Checks the fresh image before any test starts the tool: its session folder starts empty.
check "the session folder starts empty" bash -lc 'found="$(find "$HOME" -path "*/tmp/arg0*" -prune -print)"; echo "$found"; [ -z "$found" ]'

# codex is on the PATH of a login shell and reports its version.
check "codex on PATH" bash -lc "command -v codex"
check "codex version" bash -lc "codex --version"

# ripgrep is on the PATH for the tool's searches.
check "ripgrep on PATH" bash -lc "command -v rg"

# bubblewrap is on the PATH, so the Codex sandbox runs the system copy.
check "bwrap on PATH" bash -lc "command -v bwrap"

# The binary sits apart from the state dir, so a volume there leaves it in view.
check "the payload lives in the install folder" bash -lc 'case "$(readlink -f "$(command -v codex)")" in "$HOME"/.local/share/codex/*) ;; *) exit 1;; esac'
check "the payload lives beside the state dir" bash -lc 'test ! -e "$HOME/.codex/packages"'
# The tool's config arrives as a file the environment copies in, so the build leaves it to the environment.
check "the build leaves the config to the environment" test ! -e /usr/local/etc/codex/requested-config.toml
# The shared hook reads the state dir the build recorded.
check "the state dir recorded for the hook" test -f /usr/local/etc/codex/state-dir
check "the shared hook beside the feature's hook" test -f /usr/local/libexec/codex/hook.sh

# Report the results
reportResults
