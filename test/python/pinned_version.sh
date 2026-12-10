#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

PYTHON="3.15.2"
UV="0.13.13"

# The feature installs the pinned releases of Python and uv.
check "python pinned to $PYTHON" bash -lc "python3 --version | grep -qwF '$PYTHON'"
check "uv pinned to $UV" bash -lc "uv --version | grep -qwF '$UV'"

# Report the results
reportResults
