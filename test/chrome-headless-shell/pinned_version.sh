#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 159.0.8154.112" bash -c "chrome-headless-shell --version | grep -qwF '159.0.8154.112'"

# Report the results
reportResults
