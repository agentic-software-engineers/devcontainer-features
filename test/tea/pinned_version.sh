#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release, read with the color codes around the version stripped.
check "pinned to 0.16.0" bash -c "tea --version | sed 's/\x1b\[[0-9;]*m//g' | grep -qwF '0.16.0'"

# Report the results
reportResults
