#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

LINE="594"

# The newest release of the requested line is installed, whichever minor and patch that is.
check "resolved the $LINE line" bash -c "gcloud version | grep -qE '^Google Cloud SDK $LINE\.[0-9]+\.[0-9]+$'"

# Report the results
reportResults
