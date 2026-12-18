#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/latex
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/latex/.probe && rm /home/ubuntu/.local/state/latex/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# The distribution sits in the image, and the state dir holds the user's own data.
check "latex links into the TeX Live tree" bash -c "readlink -f \"\$(command -v latex)\" | grep -q '^/opt/texlive/'"

# Run the hook as a container create does
/usr/local/libexec/latex/init.sh

# The login profile points the user's trees at the state dir, and the hook creates them.
check "TEXMFHOME exported" bash -lc '[ "$TEXMFHOME" = /home/ubuntu/.local/state/latex/texmf ]'
check "TEXMFVAR exported" bash -lc '[ "$TEXMFVAR" = /home/ubuntu/.local/state/latex/texmf-var ]'
check "TEXMFCONFIG exported" bash -lc '[ "$TEXMFCONFIG" = /home/ubuntu/.local/state/latex/texmf-config ]'
check "the hook creates the user trees" \
  test -d /home/ubuntu/.local/state/latex/texmf -a -d /home/ubuntu/.local/state/latex/texmf-var -a -d /home/ubuntu/.local/state/latex/texmf-config

# A package in the user tree is found, as one the user installs themselves would be.
mkdir -p /home/ubuntu/.local/state/latex/texmf/tex/latex/probe
touch /home/ubuntu/.local/state/latex/texmf/tex/latex/probe/probe.sty
check "TeX finds a package in the state dir" \
  bash -lc 'kpsewhich probe.sty | grep -qx /home/ubuntu/.local/state/latex/texmf/tex/latex/probe/probe.sty'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/latex/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/latex/state-dir.sh latex /var/latex'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/latex/state-dir.sh latex /var/latex 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
