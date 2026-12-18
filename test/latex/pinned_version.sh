#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned TeX Live year.
check "pinned to TeX Live 2025" bash -c "latex --version | grep -qwF 'TeX Live 2025'"

# Report the results
reportResults
