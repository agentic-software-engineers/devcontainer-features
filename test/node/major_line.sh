#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 24 line" bash -c "node --version | grep -qE '^v24\.'"
# The line follows its releases alone, so its version is a plain release number.
check "resolved a release in the line" bash -c "node --version | grep -qE '^v24\.[0-9]+\.[0-9]+$'"

# Report the results
reportResults
