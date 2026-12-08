#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# Run as a non-root dev user, whose home keeps the state dir theirs across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/bend
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/bend/.probe && rm /home/ubuntu/.local/state/bend/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# The build and the hook both link the tool's home, so check that the path itself is the link.
check "home is a link to the state dir" \
  bash -c '[ -L "$HOME/.bend" ] && [ "$(readlink "$HOME/.bend")" = /home/ubuntu/.local/state/bend ]'

# Run the hook here, as a create does.
/usr/local/libexec/bend/init.sh

# The hook links the tool's home at the state dir.
check "home linked at the state dir" \
  bash -c '[ -L "$HOME/.bend" ] && [ "$(readlink -f "$HOME/.bend")" = /home/ubuntu/.local/state/bend ]'
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/bend -maxdepth 0 -perm /g+rwx,o+rwx)" ]'
check "writes to the home land in the state dir" \
  bash -c 'touch "$HOME/.bend/.probe" && test -f /home/ubuntu/.local/state/bend/.probe'

# Every create reruns the hook, which keeps an existing link working.
/usr/local/libexec/bend/init.sh
check "link survives a rerun of the hook" \
  bash -c '[ "$(readlink -f "$HOME/.bend")" = /home/ubuntu/.local/state/bend ] && test -f "$HOME/.bend/.probe"'

# Respect a link the user pointed elsewhere.
mkdir -p "$HOME/own-bend"
ln -sfn "$HOME/own-bend" "$HOME/.bend"
/usr/local/libexec/bend/init.sh
check "a link of the user's own is left in place" \
  bash -c '[ "$(readlink "$HOME/.bend")" = "$HOME/own-bend" ]'
check "the hook says why it left it" \
  bash -c '/usr/local/libexec/bend/init.sh 2>&1 >/dev/null | grep -q "already links to"'

# The hook repoints a link whose target is gone.
ln -sfn /nowhere/bend "$HOME/.bend"
/usr/local/libexec/bend/init.sh
check "a broken link is pointed back at the state dir" \
  bash -c '[ "$(readlink "$HOME/.bend")" = /home/ubuntu/.local/state/bend ]'

# The tool keeps running with its home on the volume.
check "bend runs against the state dir" bash -lc "BEND_NO_TELEMETRY=1 bend version"

# This scenario keeps the state dir on the container filesystem, which the hook warns about.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/bend/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# A path outside the home proves the guard rejects what it should.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/bend/state-dir.sh bend /var/bend'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/bend/state-dir.sh bend /var/bend 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report result
reportResults
