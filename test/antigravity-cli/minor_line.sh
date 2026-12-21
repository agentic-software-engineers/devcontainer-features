#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the newest release of the requested line, whichever patch that is.
check "resolved the 1.4 line" bash -lc "agy --version | grep -qE '(^|[^0-9.])1\.4\.[0-9]+'"

# Report the results
reportResults
