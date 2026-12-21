#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/claude-code
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/claude-code/.probe && rm /home/ubuntu/.local/state/claude-code/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/claude-code/init.sh

# The login profile points CLAUDE_CONFIG_DIR at the state dir.
check "CLAUDE_CONFIG_DIR exported" bash -lc '[ "$CLAUDE_CONFIG_DIR" = /home/ubuntu/.local/state/claude-code ]'

# The hook prepares the state dir alone, private to the dev user.
check "the hook leaves the settings to the tool" test ! -e /home/ubuntu/.local/state/claude-code/settings.json
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/claude-code -maxdepth 0 -perm /g+rwx,o+rwx)" ]'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/claude-code/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/claude-code/state-dir.sh claude-code /var/claude-code'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/claude-code/state-dir.sh claude-code /var/claude-code 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
