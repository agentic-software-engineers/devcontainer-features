#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 0.172.0" bash -lc "codex --version | grep -qwF '0.172.0'"

# Report the results
reportResults
