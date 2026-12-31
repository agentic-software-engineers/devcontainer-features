#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

LINE="2"

# The newest release of the requested line is installed, whichever minor and patch that is.
check "resolved the $LINE line" bash -c "gt --version | grep -qE '(^|[^0-9.])$LINE\.[0-9]+\.[0-9]+([^0-9.]|$)'"

# Report the results
reportResults
