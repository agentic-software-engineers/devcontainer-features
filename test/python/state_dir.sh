#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/python
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/python/.probe && rm /home/ubuntu/.local/state/python/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/python/init.sh

# The login profile keeps uv's cache and tools in the state dir, and the Pythons in their
# own tree.
check "UV_CACHE_DIR exported" bash -lc '[ "$UV_CACHE_DIR" = /home/ubuntu/.local/state/python/cache ]'
check "UV_TOOL_DIR exported" bash -lc '[ "$UV_TOOL_DIR" = /home/ubuntu/.local/state/python/tools ]'
check "UV_TOOL_BIN_DIR exported" bash -lc '[ "$UV_TOOL_BIN_DIR" = /home/ubuntu/.local/state/python/bin ]'
check "the Pythons stay in their own tree" bash -lc '[ "$UV_PYTHON_INSTALL_DIR" = /opt/python ]'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/python/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/python/state-dir.sh python /var/python'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/python/state-dir.sh python /var/python 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
