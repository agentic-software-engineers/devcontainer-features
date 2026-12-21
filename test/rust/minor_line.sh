#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 1.98 line" bash -lc "rustc --version | grep -qE '^rustc 1\.98\.[0-9]+ '"

# Report the results
reportResults
