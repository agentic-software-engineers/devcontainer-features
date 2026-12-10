#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# Rootful mode in a privileged container runs the daemon rootful, on the default socket the
# docker group reaches.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
check "daemon runs rootful" bash -c "! docker info --format '{{.SecurityOptions}}' | grep -q rootless"
check "the daemon runs without NRI, its default folder holding no plugin" bash -c "! ps -o args= -C dockerd | grep -q -- '--nri-opts'"
check "the socket belongs to the docker group" bash -c '[ "$(stat -c %G /run/docker.sock)" = docker ] && id -nG | grep -qw docker'
check "nested container runs" bash -c 'docker run --rm hello-world || { echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1; }'

# Report the results
reportResults
