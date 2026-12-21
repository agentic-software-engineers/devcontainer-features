#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# tea is on the PATH and reports its version.
check "tea on PATH" bash -c "command -v tea"
check "tea version" tea --version
# The settings sit with the feature's config.
check "the state dir recorded for the hook" test -f /usr/local/etc/tea/state-dir
check "no separate settings file beside the record" test ! -e /usr/local/etc/tea/config.env

# Report the results
reportResults
