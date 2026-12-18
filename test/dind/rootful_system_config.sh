#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The rootful daemon reads the settings in the system's config dir, ahead of those in the state dir.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
check "the daemon reads the system's settings" bash -c "ps -o args= -C dockerd | grep -q -- '--config-file /etc/docker/daemon.json'"
check "the system's settings apply" bash -c "docker info --format '{{.Labels}}' | grep -q com.example.source=system"
check "the state dir's settings stay unread" bash -c "! docker info --format '{{.Labels}}' | grep -q com.example.source=state"

# Report the results
reportResults
