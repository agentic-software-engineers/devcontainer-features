#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature brings VS Code extensions alone, so the build adds no program of its own.
check "the PATH holds no colab program" bash -lc '! command -v colab'

# Report the results
reportResults
