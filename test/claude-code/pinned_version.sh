#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 2.1.346" bash -lc "claude --version | grep -qwF '2.1.346'"

# Report the results
reportResults
