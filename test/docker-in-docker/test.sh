#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# The default confinement applies here, so this covers the client; the rootless_daemon
# scenario covers the daemon.

check "docker on PATH" bash -c "command -v docker"
check "docker version" docker --version
check "compose plugin" docker compose version
check "buildx plugin" docker buildx version
# The daemon serves on the default socket, which the CLI finds without DOCKER_HOST.
check "no DOCKER_HOST in the environment" bash -c '[ -z "${DOCKER_HOST-}" ]'
check "no DOCKER_HOST in a login shell" bash -c '[ -z "$(env -i bash -lc "echo \$DOCKER_HOST")" ]'
# The default image runs as root, which keeps the daemon down and the socket unlinked; the
# rootless_daemon scenario covers the link.
check "root leaves the socket unlinked" bash -c '[ "$(id -u)" = 0 ] && [ ! -e /run/docker.sock ] && [ ! -L /run/docker.sock ]'
# The settings sit with the feature's config, and the seccomp profile with its shipped data.
check "settings in the feature's config dir" test -f /usr/local/etc/docker-in-docker/user
check "auto mode recorded by default" bash -c '[ "$(cat /usr/local/etc/docker-in-docker/mode)" = auto ]'
check "seccomp profile in the shipped data" test -f /usr/local/share/docker-in-docker/seccomp.json
# The daemon's config arrives as a file the environment copies in, so the build records none.
check "no recorded daemon config" test ! -e /usr/local/etc/docker-in-docker/requested-daemon.json
# The shared hook reads the state dir the build recorded.
check "the state dir recorded for the hook" test -f /usr/local/etc/docker-in-docker/state-dir
check "the shared hook beside the feature's hook" test -f /usr/local/libexec/docker-in-docker/hook.sh
# The store's volume is named after the feature and the dev container it belongs to.
check "store volume named after the feature" \
  bash -c "awk '\$5 == \"/var/lib/docker\" { print \$4 }' /proc/self/mountinfo | grep -q '/docker-in-docker-[^/]*/_data\$'"

# Report result
reportResults
