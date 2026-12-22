#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

BEND="2.0.41"

# The feature installs the pinned Bend release.
check "bend pinned to $BEND" bash -lc "BEND_NO_TELEMETRY=1 bend version | grep -qwF '$BEND'"

# Report the results
reportResults
