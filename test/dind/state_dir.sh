#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/dind
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/dind/.probe && rm /home/ubuntu/.local/state/dind/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/dind/init.sh

# The login profile points DOCKER_CONFIG at the state dir.
check "DOCKER_CONFIG exported" bash -lc '[ "$DOCKER_CONFIG" = /home/ubuntu/.local/state/dind ]'
# The CLI writes its config to the state dir, as a context shows, which works offline from the daemon.
check "the CLI writes its config to the state dir" \
  bash -lc 'docker context create probe --docker host=unix:///run/docker.sock >/dev/null && test -d /home/ubuntu/.local/state/dind/contexts'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/dind/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/dind/state-dir.sh dind /var/dind'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/dind/state-dir.sh dind /var/dind 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
