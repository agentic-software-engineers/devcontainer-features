#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 2.1.336" bash -lc "claude --version | grep -qwF '2.1.336'"

# Report the results
reportResults
