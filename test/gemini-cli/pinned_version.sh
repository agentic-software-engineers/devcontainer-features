#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# The pinned release is the one installed.
check "pinned to 0.72.1" bash -lc "gemini --version | grep -qwF '0.72.1'"

# Report result
reportResults
