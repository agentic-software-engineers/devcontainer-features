#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 4.35 line" bash -lc "lean --version | grep -qE '(^|[^0-9.])4\.35\.[0-9]+'"

# Report the results
reportResults
