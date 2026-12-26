#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 596.0.1" bash -c "gcloud version | grep -qxF 'Google Cloud SDK 596.0.1'"

# Report the results
reportResults
