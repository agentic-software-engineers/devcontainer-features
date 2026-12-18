#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 0.177.4" bash -lc "codex --version | grep -qwF '0.177.4'"

# Report the results
reportResults
