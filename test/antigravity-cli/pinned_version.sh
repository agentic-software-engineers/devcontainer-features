#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 1.6.1" bash -lc "agy --version | grep -qwF '1.6.1'"

# Report the results
reportResults
