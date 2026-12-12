#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 2.4.6" bash -lc "opencode --version | grep -qwF 'v2.4.6'"

# Report the results
reportResults
