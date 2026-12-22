#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The latest channel installs a release that runs, whichever one it is.
check "resolved release runs" bash -lc "node --version"
# The channel follows releases alone, so its version is a plain release number.
check "resolved a release" bash -lc 'node --version | grep -qE "^v[0-9]+\.[0-9]+\.[0-9]+$"'

# Report the results
reportResults
