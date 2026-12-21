#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The incus client is on the PATH and reports its version.
check "incus on PATH" bash -c "command -v incus"
check "incus version" incus --version

# Report the results
reportResults
