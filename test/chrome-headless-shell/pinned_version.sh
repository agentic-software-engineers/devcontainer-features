#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 160.0.8195.19" bash -c "chrome-headless-shell --version | grep -qwF '160.0.8195.19'"

# Report the results
reportResults
