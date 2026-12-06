#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# A plugin in the folder the option names starts the rootful daemon with NRI, which looks for plugins in that folder.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
check "the daemon looks for NRI plugins in the named folder" bash -c "ps -o args= -C dockerd | grep -q -- '--nri-opts=enable=true,plugin-path=/opt/example/nri'"
check "the daemon starts NRI" bash -c "grep -q 'Starting NRI' /tmp/dockerd.log"
check "nested container runs" bash -c 'docker run --rm hello-world || { echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1; }'

# Report result
reportResults
