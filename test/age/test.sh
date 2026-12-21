#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# age and age-keygen are on the PATH, and age reports its version.
check "age on PATH" bash -c "command -v age"
check "age version" age --version
check "age-keygen on PATH" bash -c "command -v age-keygen"

# Report the results
reportResults
