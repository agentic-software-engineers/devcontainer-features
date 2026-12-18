#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 3.14 line" bash -lc "python3 --version | grep -qE '^Python 3\.14\.[0-9]+$'"

# Report the results
reportResults
