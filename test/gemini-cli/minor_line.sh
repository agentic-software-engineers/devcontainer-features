#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 0.71 line" bash -lc "gemini --version | grep -qE '(^|[^0-9.])0\.71\.[0-9]+'"

# Report result
reportResults
