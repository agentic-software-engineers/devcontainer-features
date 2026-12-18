#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 5.3.1" bash -c "blender --version | grep -qwF 'Blender 5.3.1'"

# Report the results
reportResults
