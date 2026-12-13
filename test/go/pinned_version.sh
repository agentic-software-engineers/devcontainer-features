#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 1.27.5" bash -lc "go version | grep -qwF 'go1.27.5'"

# Report the results
reportResults
