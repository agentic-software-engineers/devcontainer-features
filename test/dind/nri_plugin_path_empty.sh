#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# A named folder without plugins starts the rootful daemon without NRI, whatever the default folder holds.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
check "the daemon runs without NRI" bash -c "! ps -o args= -C dockerd | grep -q -- '--nri-opts'"
check "nested container runs" bash -c 'docker run --rm hello-world || { echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1; }'

# Report result
reportResults
