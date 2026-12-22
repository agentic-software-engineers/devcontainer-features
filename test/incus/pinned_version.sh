#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

INCUS="7.8.0"

# The feature installs the pinned release, which names a .0 release by its major and minor.
check "incus pinned to $INCUS" bash -c "[ \"\$(incus --version)\" = '${INCUS%.0}' ]"

# Report the results
reportResults
