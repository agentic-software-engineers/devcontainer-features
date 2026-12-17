#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 2.1.347" bash -lc "claude --version | grep -qwF '2.1.347'"

# Report the results
reportResults
