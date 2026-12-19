#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The image carries no session folders from the build's run of the tool, checked before any check
# starts the tool, so its first start finds only folders of its own to tidy.
check "no session folders from the build" bash -lc 'found="$(find "$HOME" -path "*/tmp/arg0*" -prune -print)"; echo "$found"; [ -z "$found" ]'

# codex is on the PATH of a login shell and reports its version.
check "codex on PATH" bash -lc "command -v codex"
check "codex version" bash -lc "codex --version"

# ripgrep is on the PATH for the tool's searches.
check "ripgrep on PATH" bash -lc "command -v rg"

# bubblewrap is on the PATH, so the Codex sandbox runs the system copy.
check "bwrap on PATH" bash -lc "command -v bwrap"

# The binary sits apart from the state dir, so a volume there leaves it in view.
check "payload outside the state dir" bash -lc 'case "$(readlink -f "$(command -v codex)")" in "$HOME"/.local/share/codex/*) ;; *) exit 1;; esac'
check "state dir holds no payload" bash -lc 'test ! -e "$HOME/.codex/packages"'
# The tool's config arrives as a file the environment copies in, so the build records none.
check "no recorded config" test ! -e /usr/local/etc/codex/requested-config.toml
# The shared hook reads the state dir the build recorded.
check "the state dir recorded for the hook" test -f /usr/local/etc/codex/state-dir
check "the shared hook beside the feature's hook" test -f /usr/local/libexec/codex/hook.sh

# Report the results
reportResults
