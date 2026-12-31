#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 2.3.0" bash -c "gt --version | grep -qwF '2.3.0'"

# Report the results
reportResults
