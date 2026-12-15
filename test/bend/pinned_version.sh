#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

check "pinned to 2.0.40" bash -lc "BEND_NO_TELEMETRY=1 bend version | grep -qwF '2.0.40'"

# Report result
reportResults
