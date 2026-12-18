#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/tea
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/tea/.probe && rm /home/ubuntu/.local/state/tea/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# The build already links the config dir itself to the state dir.
check "config dir is a link to the state dir" \
  bash -c '[ -L "$HOME/.config/tea" ] && [ "$(readlink "$HOME/.config/tea")" = /home/ubuntu/.local/state/tea ]'

# Run the hook as a container create does
/usr/local/libexec/tea/init.sh

# The hook links the tool's config dir at the state dir, where config writes land.
check "config dir linked at the state dir" \
  bash -c '[ -L "$HOME/.config/tea" ] && [ "$(readlink -f "$HOME/.config/tea")" = /home/ubuntu/.local/state/tea ]'
check "config writes land in the state dir" \
  bash -c 'touch "$HOME/.config/tea/config.yml" && test -f /home/ubuntu/.local/state/tea/config.yml'

# Every create reruns the hook, which keeps an existing link working.
/usr/local/libexec/tea/init.sh
check "link survives a rerun of the hook" \
  bash -c '[ "$(readlink -f "$HOME/.config/tea")" = /home/ubuntu/.local/state/tea ] && test -f "$HOME/.config/tea/config.yml"'

# The hook leaves a link the user pointed elsewhere in place and says why.
mkdir -p "$HOME/own-tea"
ln -sfn "$HOME/own-tea" "$HOME/.config/tea"
/usr/local/libexec/tea/init.sh
check "a link of the user's own is left in place" \
  bash -c '[ "$(readlink "$HOME/.config/tea")" = "$HOME/own-tea" ]'
check "the hook says why it left it" \
  bash -c '/usr/local/libexec/tea/init.sh 2>&1 >/dev/null | grep -q "already links to"'

# A relative target counts from the link's own directory.
ln -sfn ../own-tea "$HOME/.config/tea"
/usr/local/libexec/tea/init.sh
check "a relative link of the user's own is left in place" \
  bash -c '[ "$(readlink "$HOME/.config/tea")" = ../own-tea ]'

# The hook repoints a link whose target is gone.
ln -sfn /nowhere/tea "$HOME/.config/tea"
/usr/local/libexec/tea/init.sh
check "a broken link is pointed back at the state dir" \
  bash -c '[ "$(readlink "$HOME/.config/tea")" = /home/ubuntu/.local/state/tea ]'

# The binary keeps running with its config on the volume.
check "tea runs against the state dir" bash -lc "tea --version"

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/tea/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# A state dir that is the config dir itself stays as it is. Pointing the config home at its
# parent sets that up.
find /home/ubuntu/.local/state/tea -mindepth 1 -delete
check "a state dir that is already the config dir is left alone" \
  bash -c 'XDG_CONFIG_HOME="$HOME" /usr/local/libexec/tea/init.sh \
           && [ -d /home/ubuntu/.local/state/tea ] && [ ! -L /home/ubuntu/.local/state/tea ]'

# The hook points out a config file the tool reads ahead of the config dir.
rm -f "$HOME/.config/tea/config.yml"
mkdir -p "$HOME/.tea" && touch "$HOME/.tea/tea.yml"
check "the hook reports the legacy config path" \
  bash -c '/usr/local/libexec/tea/init.sh 2>&1 >/dev/null | grep -q "is the config tea will read"'

# A config in the config dir takes precedence, so the hook stays quiet.
touch "$HOME/.config/tea/config.yml"
check "the hook stays quiet once the config dir holds a config" \
  bash -c '[ -z "$(/usr/local/libexec/tea/init.sh 2>&1 >/dev/null | grep "is the config tea will read")" ]'
rm -rf "$HOME/.tea"

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/tea/state-dir.sh tea /var/tea'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/tea/state-dir.sh tea /var/tea 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
