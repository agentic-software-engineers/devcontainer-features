#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# tofu is on the PATH and reports its version.
check "tofu on PATH" bash -c "command -v tofu"
check "tofu version" tofu version

# Report the results
reportResults
