#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# gt is on the PATH of a login shell and reports its version.
check "gt on PATH" bash -lc "command -v gt"
check "gt version" bash -lc "gt --version"
# The single binary sits with the other local programs.
check "gt installed as a single binary" test -x /usr/local/bin/gt
# The feature keeps the tool's own defaults.
check "config dir left at the vendor default" bash -lc '[ -z "${GITEA_CLI_CONFIG_DIR:-}" ]'

# Report the results
reportResults
