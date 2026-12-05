#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

check "pinned to 1.4.0" bash -c "age --version | grep -qwF 'v1.4.0'"

# Report result
reportResults
