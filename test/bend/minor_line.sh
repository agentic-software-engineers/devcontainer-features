#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 2.0 line" bash -lc "BEND_NO_TELEMETRY=1 bend version | grep -qE '(^|[^0-9.])2\.0\.[0-9]+'"

# Report the results
reportResults
