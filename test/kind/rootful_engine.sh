#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# kind runs its clusters on the Docker engine the dev container brings, rootful where the
# container runtime grants it.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
check "daemon runs rootful" bash -c "! docker info --format '{{.SecurityOptions}}' | grep -q rootless"
check "kind runs" kind version

# Report the results
reportResults
