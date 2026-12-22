#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/lean
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/lean/.probe && rm /home/ubuntu/.local/state/lean/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/lean/init.sh

# The login profile puts the build caches in the state dir.
check "lake's cache is in the state dir" bash -lc '[ "$LAKE_CACHE_DIR" = /home/ubuntu/.local/state/lean/lake ]'
check "mathlib's cache is in the state dir" bash -lc '[ "$MATHLIB_CACHE_DIR" = /home/ubuntu/.local/state/lean/mathlib ]'

# The toolchain stays in its own tree, so a volume at the state dir leaves it in view.
check "the toolchain stays outside the state dir" bash -lc 'case "$(readlink -f "$(command -v lean)")" in /opt/lean/*) ;; *) exit 1;; esac'
check "lean runs with the caches moved" bash -lc "lean --version"

# The hook keeps the state dir private to the dev user.
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/lean -maxdepth 0 -perm /g+rwx,o+rwx)" ]'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/lean/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/lean/state-dir.sh lean /var/lean'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/lean/state-dir.sh lean /var/lean 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
