#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# chrome-headless-shell is on the PATH and reports its version.
check "chrome-headless-shell on PATH" bash -c "command -v chrome-headless-shell"
check "chrome-headless-shell version" chrome-headless-shell --version

# Report the results
reportResults
