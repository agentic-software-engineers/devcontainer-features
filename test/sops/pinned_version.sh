#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The feature installs the pinned release.
check "pinned to 3.13.3" bash -c "sops --version --disable-version-check | grep -qwF '3.13.3'"

# Report the results
reportResults
