#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

check "pinned to 5.3.0" bash -c "blender --version | grep -qwF 'Blender 5.3.0'"

# Report result
reportResults
