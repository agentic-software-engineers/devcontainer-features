#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# claude is on the PATH of a login shell and reports its version.
check "claude on PATH" bash -lc "command -v claude"
check "claude version" bash -lc "claude --version"
# The feature keeps the tool's own defaults, which the environment hardens through its variables.
check "nonessential traffic left at the vendor default" bash -lc '[ -z "${CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC:-}" ]'
# The tool's config arrives as a file the environment copies in, so the build leaves it to the environment.
check "the build leaves the settings to the environment" test ! -e /usr/local/etc/claude-code/requested-settings.json

# Report the results
reportResults
