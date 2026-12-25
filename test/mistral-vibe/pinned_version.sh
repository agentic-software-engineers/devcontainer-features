#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 3.2.8" bash -lc "vibe --version | grep -qwF '3.2.8'"

# Report the results
reportResults
