#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The background daemon answers through the published name.
check "daemon reachable" bash -c 'for _ in $(seq 30); do docker info >/dev/null 2>&1 && exit 0; sleep 1; done; echo "--- dockerd.log ---" >&2; tail -40 /tmp/dockerd.log >&2; exit 1'
# The published name leads to the socket of the user this shell runs as.
check "the default socket leads to the remote user's daemon" bash -c '[ "$(readlink /run/docker.sock)" = "/run/user/$(id -u)/docker.sock" ]'
# The daemon runs rootless.
check "daemon runs rootless" bash -c "docker info --format '{{.SecurityOptions}}' | grep -q rootless"
# The container runs unprivileged, as the capabilities granted to pid 1 show.
check "container is unprivileged" bash -c 'bnd=$(awk "/^CapBnd:/ {print \$2}" /proc/1/status); [ $((0x$bnd >> 21 & 1)) -eq 0 ]'
# The daemon stores its images with the overlay2 driver.
check "overlay2 storage driver" bash -c "docker info --format '{{.Driver}}' | grep -qx overlay2"
# A nested container runs, with the daemon's log shown when it fails.
check "nested container runs" bash -c 'docker run --rm hello-world || { echo "--- dockerd.log ---" >&2; cat /tmp/dockerd.log >&2; exit 1; }'
# The pull above went through the proxy on the dev container's loopback.
check "the pull went through the proxy on the loopback" bash -c 'grep -q "CONNECT registry-1.docker.io" /tmp/tinyproxy.log || { cat /tmp/tinyproxy.log >&2; exit 1; }'

# A daemon config that lands in the state dir takes effect without a restart of the container.
echo '{"debug": true}' > /home/ubuntu/.local/state/dind/daemon.json
check "a new daemon config takes effect" bash -c 'for _ in $(seq 60); do [ "$(docker info --format "{{.Debug}}" 2>/dev/null)" = true ] && exit 0; sleep 1; done; cat /tmp/dockerd.log >&2; exit 1'

# Report the results
reportResults
