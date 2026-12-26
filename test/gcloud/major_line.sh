#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever minor and patch that is.
check "resolved the 594 line" bash -c "gcloud version | grep -qE '^Google Cloud SDK 594\.[0-9]+\.[0-9]+$'"

# Report the results
reportResults
