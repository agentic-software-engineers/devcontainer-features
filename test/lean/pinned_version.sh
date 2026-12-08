#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

check "pinned to 4.36.0" bash -lc "lean --version | grep -qwF '4.36.0'"

# Report result
reportResults
