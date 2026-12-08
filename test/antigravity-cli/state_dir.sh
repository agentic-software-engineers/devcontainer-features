#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# Run as a non-root dev user, whose home keeps the state dir theirs across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/antigravity-cli
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/antigravity-cli/.probe && rm /home/ubuntu/.local/state/antigravity-cli/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# The build and the hook both link the tool's home, so check that the path itself is the link.
check "home is a link to the state dir" \
  bash -c '[ -L "$HOME/.gemini" ] && [ "$(readlink "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ]'

# Run the hook here, as a create does.
/usr/local/libexec/antigravity-cli/init.sh

# The hook links the tool's home at the state dir and writes no settings of its own.
check "home linked at the state dir" \
  bash -c '[ -L "$HOME/.gemini" ] && [ "$(readlink -f "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ]'
check "the hook writes no settings" test ! -e /home/ubuntu/.local/state/antigravity-cli/antigravity-cli/settings.json
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/antigravity-cli -maxdepth 0 -perm /g+rwx,o+rwx)" ]'
check "writes to the home land in the state dir" \
  bash -c 'touch "$HOME/.gemini/.probe" && test -f /home/ubuntu/.local/state/antigravity-cli/.probe'

# Every create reruns the hook, which keeps an existing link working.
/usr/local/libexec/antigravity-cli/init.sh
check "link survives a rerun of the hook" \
  bash -c '[ "$(readlink -f "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ] && test -f "$HOME/.gemini/.probe"'

# Respect a link the user pointed elsewhere.
mkdir -p "$HOME/own-gemini"
ln -sfn "$HOME/own-gemini" "$HOME/.gemini"
/usr/local/libexec/antigravity-cli/init.sh
check "a link of the user's own is left in place" \
  bash -c '[ "$(readlink "$HOME/.gemini")" = "$HOME/own-gemini" ]'
check "the hook says why it left it" \
  bash -c '/usr/local/libexec/antigravity-cli/init.sh 2>&1 >/dev/null | grep -q "already links to"'

# The hook repoints a link whose target is gone.
ln -sfn /nowhere/gemini "$HOME/.gemini"
/usr/local/libexec/antigravity-cli/init.sh
check "a broken link is pointed back at the state dir" \
  bash -c '[ "$(readlink "$HOME/.gemini")" = /home/ubuntu/.local/state/antigravity-cli ]'

# The tool keeps running with its home on the volume.
check "agy runs against the state dir" bash -lc "agy --version"

# This scenario keeps the state dir on the container filesystem, which the hook warns about.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/antigravity-cli/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# A path outside the home proves the guard rejects what it should.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/antigravity-cli/state-dir.sh antigravity-cli /var/antigravity-cli'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/antigravity-cli/state-dir.sh antigravity-cli /var/antigravity-cli 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report result
reportResults
