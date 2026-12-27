#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 1.13.13" bash -c "tofu version | grep -qxF 'OpenTofu v1.13.13'"

# Report the results
reportResults
