#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

LEAN="4.37.1"

# The feature installs the pinned Lean release.
check "lean pinned to $LEAN" bash -lc "lean --version | grep -qwF '$LEAN'"

# Report the results
reportResults
