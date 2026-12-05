#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

check "pinned to 158.0.8127.107" bash -c "chrome-headless-shell --version | grep -qwF '158.0.8127.107'"

# Report result
reportResults
