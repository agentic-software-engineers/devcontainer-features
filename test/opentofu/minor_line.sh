#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 1.12 line" bash -c "tofu version | grep -qE '^OpenTofu v1\.12\.[0-9]+$'"

# Report the results
reportResults
