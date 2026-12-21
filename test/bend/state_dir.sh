#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/bend
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/bend/.probe && rm /home/ubuntu/.local/state/bend/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# The build links the tool's home at the state dir already.
check "home is a link to the state dir" \
  bash -c '[ -L "$HOME/.bend" ] && [ "$(readlink "$HOME/.bend")" = /home/ubuntu/.local/state/bend ]'

# Run the hook as a container create does
/usr/local/libexec/bend/init.sh

# The hook keeps the home linked at the state dir, private to the dev user, with writes landing there.
check "home linked at the state dir" \
  bash -c '[ -L "$HOME/.bend" ] && [ "$(readlink -f "$HOME/.bend")" = /home/ubuntu/.local/state/bend ]'
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/bend -maxdepth 0 -perm /g+rwx,o+rwx)" ]'
check "writes to the home land in the state dir" \
  bash -c 'touch "$HOME/.bend/.probe" && test -f /home/ubuntu/.local/state/bend/.probe'

# Run the hook again, as every container create does
/usr/local/libexec/bend/init.sh

# A rerun of the hook keeps the existing link working.
check "link survives a rerun of the hook" \
  bash -c '[ "$(readlink -f "$HOME/.bend")" = /home/ubuntu/.local/state/bend ] && test -f "$HOME/.bend/.probe"'

# Point the home at a folder of the user's own
mkdir -p "$HOME/own-bend"
ln -sfn "$HOME/own-bend" "$HOME/.bend"
/usr/local/libexec/bend/init.sh

# The hook leaves a link of the user's own in place and says why.
check "a link of the user's own is left in place" \
  bash -c '[ "$(readlink "$HOME/.bend")" = "$HOME/own-bend" ]'
check "the hook says why it left it" \
  bash -c '/usr/local/libexec/bend/init.sh 2>&1 >/dev/null | grep -q "already links to"'

# Point the home at a folder that is gone
ln -sfn /nowhere/bend "$HOME/.bend"
/usr/local/libexec/bend/init.sh

# The hook points a broken link back at the state dir.
check "a broken link is pointed back at the state dir" \
  bash -c '[ "$(readlink "$HOME/.bend")" = /home/ubuntu/.local/state/bend ]'

# The tool keeps running with its home on the volume.
check "bend runs against the state dir" bash -lc "BEND_NO_TELEMETRY=1 bend version"

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/bend/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/bend/state-dir.sh bend /var/bend'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/bend/state-dir.sh bend /var/bend 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
