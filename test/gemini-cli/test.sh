#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# gemini is on the PATH of a login shell, which reads the feature's profile.
check "gemini on PATH" bash -lc "command -v gemini"

# gemini reports its version.
check "gemini version" bash -lc "gemini --version"

# The package sits in a tree of its own, with its command linked onto the PATH.
check "gemini installed in its own tree" bash -c 'case "$(readlink -f /usr/local/bin/gemini)" in /opt/gemini-cli/*) ;; *) exit 1;; esac'

# The tree belongs to root, so the tool stays at the release the build installed.
check "the tree belongs to root" bash -c '[ "$(stat -c %U /opt/gemini-cli)" = root ]'

# ripgrep is on the PATH, so the tool's searches need no download.
check "ripgrep on PATH" bash -lc "command -v rg"

# The tool's home keeps the vendor default when no state dir is set.
check "home left at the vendor default" bash -lc '[ -z "${GEMINI_CLI_HOME:-}" ]'

# The tool's config arrives as a file the environment copies in, so the build records none.
check "no recorded settings" test ! -e /usr/local/etc/gemini-cli/requested-settings.json

# Report result
reportResults
