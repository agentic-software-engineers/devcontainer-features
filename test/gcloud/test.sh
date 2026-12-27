#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# gcloud is on the PATH and reports its version.
check "gcloud on PATH" bash -c "command -v gcloud"
check "gcloud version" gcloud version

# Report the results
reportResults
