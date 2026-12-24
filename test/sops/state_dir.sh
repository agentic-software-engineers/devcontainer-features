#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/sops
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/sops/.probe && rm /home/ubuntu/.local/state/sops/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/sops/init.sh

# The login profile points the tool at the key file in the state dir.
check "SOPS_AGE_KEY_FILE exported" bash -lc '[ "$SOPS_AGE_KEY_FILE" = /home/ubuntu/.local/state/sops/keys.txt ]'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/sops/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/sops/state-dir.sh sops /var/sops'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/sops/state-dir.sh sops /var/sops 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
