#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 3.1 line" bash -lc "vibe --version | grep -qE '(^|[^0-9.])3\.1\.[0-9]+'"

# Report the results
reportResults
