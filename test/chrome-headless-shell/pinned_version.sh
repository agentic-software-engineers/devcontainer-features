#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 157.0.8103.38" bash -c "chrome-headless-shell --version | grep -qwF '157.0.8103.38'"

# Report the results
reportResults
