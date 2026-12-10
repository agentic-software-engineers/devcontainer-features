#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/node
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/node/.probe && rm /home/ubuntu/.local/state/node/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/node/init.sh

# The login profile keeps npm's cache and user config in the state dir.
check "NPM_CONFIG_CACHE exported" bash -lc '[ "$NPM_CONFIG_CACHE" = /home/ubuntu/.local/state/node/cache ]'
check "NPM_CONFIG_USERCONFIG exported" bash -lc '[ "$NPM_CONFIG_USERCONFIG" = /home/ubuntu/.local/state/node/npmrc ]'
# Global packages live with their Node version, whose commands are on the PATH.
check "global commands on the PATH" bash -lc 'case ":$PATH:" in *":/opt/nvm/current/bin:"*) ;; *) exit 1;; esac'

# The hook keeps its output private to the dev user.
check "hook output private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/node /home/ubuntu/.local/state/node/cache -maxdepth 0 -perm /g+rwx,o+rwx)" ]'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/node/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/node/state-dir.sh node /var/node'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/node/state-dir.sh node /var/node 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
