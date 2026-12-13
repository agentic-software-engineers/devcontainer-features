#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

check "pinned to 3.2.1" bash -lc "vibe --version | grep -qwF '3.2.1'"

# Report result
reportResults
