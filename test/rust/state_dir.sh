#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/rust
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/rust/.probe && rm /home/ubuntu/.local/state/rust/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/rust/init.sh

# The login profile makes the state dir cargo's home.
check "CARGO_HOME is the state dir" bash -lc '[ "$CARGO_HOME" = /home/ubuntu/.local/state/rust ]'

# A tool installed with cargo lands in the state dir and runs from the PATH.
project="$(mktemp -d)"
check "cargo install lands in the state dir" bash -lc "cd '$project' && cargo new -q --offline probe && cargo install -q --offline --path probe && [ -x /home/ubuntu/.local/state/rust/bin/probe ]"
check "the installed tool runs from the PATH" bash -lc "probe | grep -qx 'Hello, world!'"

# The hook keeps the state dir private to the dev user.
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/rust -maxdepth 0 -perm /g+rwx,o+rwx)" ]'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/rust/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/rust/state-dir.sh rust /var/rust'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/rust/state-dir.sh rust /var/rust 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
