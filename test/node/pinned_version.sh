#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

NODE="26.13.1"
NVM="0.41.0"

# The feature installs the pinned releases of Node and nvm.
check "node pinned to $NODE" bash -lc "node --version | grep -qwF 'v$NODE'"
check "nvm pinned to $NVM" bash -lc "nvm --version | grep -qwF '$NVM'"

# Report the results
reportResults
