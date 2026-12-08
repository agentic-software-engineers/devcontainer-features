#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# The pinned release is the one installed.
check "pinned to 1.5.26" bash -lc "agy --version | grep -qwF '1.5.26'"

# Report result
reportResults
