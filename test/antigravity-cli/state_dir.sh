#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The non-root dev user owns the state dir and the folders above it, which keeps them theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/antigravity-cli
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/antigravity-cli/.probe && rm /home/ubuntu/.local/state/antigravity-cli/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# The build links the tool's home, so the path itself is the link.
check "home is a link to the state dir" \
  bash -c '[ -L "$HOME/.gemini" ] && [ "$(readlink "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ]'

# Run the hook here, as a create does
/usr/local/libexec/antigravity-cli/init.sh

# The hook links the tool's home at the state dir and leaves the settings to the tool.
check "home linked at the state dir" \
  bash -c '[ -L "$HOME/.gemini" ] && [ "$(readlink -f "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ]'
check "the hook leaves the settings to the tool" test ! -e /home/ubuntu/.local/state/antigravity-cli/antigravity-cli/settings.json
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/antigravity-cli -maxdepth 0 -perm /g+rwx,o+rwx)" ]'
check "writes to the home land in the state dir" \
  bash -c 'touch "$HOME/.gemini/.probe" && test -f /home/ubuntu/.local/state/antigravity-cli/.probe'
check "the extension's slot in the state dir links the feature's binary" \
  bash -c '[ "$(readlink /home/ubuntu/.local/state/antigravity-cli/bin/agy)" = /usr/local/bin/agy ]'

# Rerun the hook, as every create does
/usr/local/libexec/antigravity-cli/init.sh

# The hook keeps an existing link working.
check "link survives a rerun of the hook" \
  bash -c '[ "$(readlink -f "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ] && test -f "$HOME/.gemini/.probe"'

# Point the home at a folder of the user's own and rerun the hook
mkdir -p "$HOME/own-gemini"
ln -sfn "$HOME/own-gemini" "$HOME/.gemini"
/usr/local/libexec/antigravity-cli/init.sh

# The hook leaves a link of the user's own in place and says why.
check "a link of the user's own is left in place" \
  bash -c '[ "$(readlink "$HOME/.gemini")" = "$HOME/own-gemini" ]'
check "the hook says why it left it" \
  bash -c '/usr/local/libexec/antigravity-cli/init.sh 2>&1 >/dev/null | grep -q "already links to"'

# Point the home at a target that is gone and rerun the hook
ln -sfn /nowhere/gemini "$HOME/.gemini"
/usr/local/libexec/antigravity-cli/init.sh

# The hook repoints a link whose target is gone.
check "a broken link is pointed back at the state dir" \
  bash -c '[ "$(readlink "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ]'

# Put a binary of the user's own in the extension's slot and rerun the hook
rm "$HOME/.gemini/bin/agy"
printf '#!/bin/sh\n' > "$HOME/.gemini/bin/agy"
/usr/local/libexec/antigravity-cli/init.sh

# The hook leaves a binary of the user's own in the slot and says why.
check "a binary of the user's own is left in the slot" \
  bash -c '[ ! -L "$HOME/.gemini/bin/agy" ] && [ -f "$HOME/.gemini/bin/agy" ]'
check "the hook says why it kept it" \
  bash -c '/usr/local/libexec/antigravity-cli/init.sh 2>&1 >/dev/null | grep -q "keeping the existing $HOME/.gemini/bin/agy"'

# The tool keeps running with its home on the volume.
check "agy runs against the state dir" bash -lc "agy --version"

# This scenario keeps the state dir on the container filesystem, which the hook warns about.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/antigravity-cli/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/antigravity-cli/state-dir.sh antigravity-cli /var/antigravity-cli'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/antigravity-cli/state-dir.sh antigravity-cli /var/antigravity-cli 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
