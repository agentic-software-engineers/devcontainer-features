#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

KIND="0.33.0"
KUBECTL="1.38.0"

# The feature installs the pinned releases of kind and kubectl.
check "kind pinned to $KIND" bash -lc "kind version | grep -qwF 'v$KIND'"
check "kubectl pinned to $KUBECTL" bash -lc "kubectl version --client | grep -qwF 'v$KUBECTL'"

# Report the results
reportResults
