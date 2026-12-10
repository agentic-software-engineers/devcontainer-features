#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# sops is on the PATH and reports its version.
check "sops on PATH" bash -c "command -v sops"
check "sops version" sops --version --disable-version-check

# Report the results
reportResults
