#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 1.136.0" bash -lc "glab --version | grep -qwF 'glab 1.136.0'"

# Report the results
reportResults
