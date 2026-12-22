#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 7.0 line" bash -c "incus --version | grep -qE '^7\.0(\.[0-9]+)?$'"

# Report the results
reportResults
