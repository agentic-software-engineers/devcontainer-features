#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 2.108.0" bash -lc "gh --version | grep -qwF 'gh version 2.108.0'"

# Report the results
reportResults
