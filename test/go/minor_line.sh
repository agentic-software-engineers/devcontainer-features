#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 1.26 line" bash -lc "go version | grep -qE ' go1\.26\.[0-9]+ '"

# Report the results
reportResults
