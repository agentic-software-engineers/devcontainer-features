#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# The newest release of the requested line is installed, whichever patch that is.
check "resolved the 5.3 line" bash -c "blender --version | grep -qE '^Blender 5\.3\.[0-9]+'"

# Report result
reportResults
