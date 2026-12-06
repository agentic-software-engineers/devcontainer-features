#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# A plugin in the default folder starts the rootful daemon with NRI, which goes on past a plugin that ends at once.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
check "the daemon looks for NRI plugins in the default folder" bash -c "ps -o args= -C dockerd | grep -q -- '--nri-opts=enable=true,plugin-path=/usr/libexec/docker/nri-plugins'"
check "the daemon starts NRI" bash -c "grep -q 'Starting NRI' /tmp/dockerd.log"
check "nested container runs" bash -c 'docker run --rm hello-world || { echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1; }'

# Report result
reportResults
