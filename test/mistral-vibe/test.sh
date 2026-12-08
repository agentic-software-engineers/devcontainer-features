#!/bin/bash
set -e

# Import the test library
source dev-container-features-test-lib

# Use a login shell, which reads the feature's profile.
check "vibe on PATH" bash -lc "command -v vibe"
check "vibe version" bash -lc "vibe --version"
check "vibe-acp on PATH" bash -lc "command -v vibe-acp"

# The package sits in a tree of its own with the Python it runs on, its commands linked onto the PATH.
check "vibe installed in its own tree" bash -c 'case "$(readlink -f /usr/local/bin/vibe)" in /opt/mistral-vibe/*) ;; *) exit 1;; esac'
# The tree belongs to root, so the tool stays at the release the build installed.
check "the tree belongs to root" bash -c '[ "$(stat -c %U /opt/mistral-vibe)" = root ]'
check "the tool's own updater is off" bash -lc '[ "$VIBE_ENABLE_AUTO_UPDATE" = false ]'
# uv serves the build alone, so the image carries no uv of this feature's.
check "no uv left on the PATH" bash -lc '! command -v uv'

# The feature keeps the tool's other defaults, which the environment hardens through its variables.
check "telemetry left at the vendor default" bash -lc '[ -z "${VIBE_ENABLE_TELEMETRY:-}" ]'
check "home left at the vendor default" bash -lc '[ -z "${VIBE_HOME:-}" ]'
# The tool's config arrives as a file the environment copies in, so the build records none.
check "no recorded config" test ! -e /usr/local/etc/mistral-vibe/requested-config.toml

# Report result
reportResults
