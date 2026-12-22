#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the dev user.
check "state dir pre-created" test -d /home/ubuntu/.local/state/mistral-vibe

# The dev user can write to the state dir.
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/mistral-vibe/.probe && rm /home/ubuntu/.local/state/mistral-vibe/.probe'

# The folders above the state dir belong to the dev user.
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/mistral-vibe/init.sh

# The tool's home points at the state dir.
check "VIBE_HOME exported" bash -lc '[ "$VIBE_HOME" = /home/ubuntu/.local/state/mistral-vibe ]'

# The hook prepares the state dir alone and leaves its config to the tool.
check "the hook leaves the config to the tool" test ! -e /home/ubuntu/.local/state/mistral-vibe/config.toml

# The hook keeps the state dir private to the dev user.
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/mistral-vibe -maxdepth 0 -perm /g+rwx,o+rwx)" ]'

# The tool runs with its home in the state dir.
check "vibe runs against the state dir" bash -lc "vibe --version"

# The hook warns about a state dir on the container filesystem.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/mistral-vibe/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/mistral-vibe/state-dir.sh mistral-vibe /var/mistral-vibe'

# The refusal names the home.
check "the refusal names the home" \
  bash -c '/usr/local/libexec/mistral-vibe/state-dir.sh mistral-vibe /var/mistral-vibe 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
