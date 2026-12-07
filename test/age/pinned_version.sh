#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 1.3.2" bash -c "age --version | grep -qwF 'v1.3.2'"

# Report the results
reportResults
