#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# Rootful mode in a container without the privileges keeps the daemon down and says why.
check "the daemon stays down" bash -c 'sleep 5; ! docker info >/dev/null 2>&1'
check "the log names what rootful mode needs" \
  grep -qx "docker-in-docker: rootful mode needs a privileged container runtime, the daemon stays down" /tmp/dockerd.log

# Report result
reportResults
