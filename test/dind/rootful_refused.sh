#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# Rootful mode in a container short of the privileges keeps the daemon down and says why.
check "the daemon stays down" bash -c 'sleep 5; ! docker info >/dev/null 2>&1'
check "the log names what rootful mode needs" \
  grep -qx "dind: rootful mode needs a privileged container runtime, the daemon stays down" /tmp/dockerd.log

# Report the results
reportResults
