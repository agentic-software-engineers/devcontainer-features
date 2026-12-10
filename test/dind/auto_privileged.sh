#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# A privileged container whose root is root on the host keeps auto mode rootless.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
check "daemon runs rootless" bash -c "docker info --format '{{.SecurityOptions}}' | grep -q rootless"

# Report the results
reportResults
