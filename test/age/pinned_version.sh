#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 1.4.0" bash -c "age --version | grep -qwF 'v1.4.0'"

# Report the results
reportResults
