#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The pinned release is the one installed.
check "pinned to 2.4.4" bash -lc "opencode --version | grep -qwF 'v2.4.4'"

# Report the results
reportResults
