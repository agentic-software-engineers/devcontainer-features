#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 1.5.26" bash -lc "agy --version | grep -qwF '1.5.26'"

# Report the results
reportResults
