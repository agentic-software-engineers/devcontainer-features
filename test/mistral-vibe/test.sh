#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# vibe is on the PATH of a login shell, which reads the feature's profile.
check "vibe on PATH" bash -lc "command -v vibe"

# vibe reports its version.
check "vibe version" bash -lc "vibe --version"

# The agent protocol server sits beside vibe on the PATH.
check "vibe-acp on PATH" bash -lc "command -v vibe-acp"

# The package sits in a tree of its own with the Python it runs on, its commands linked onto the PATH.
check "vibe installed in its own tree" bash -c 'case "$(readlink -f /usr/local/bin/vibe)" in /opt/mistral-vibe/*) ;; *) exit 1;; esac'

# The tree belongs to root, so the tool stays at the release the build installed.
check "the tree belongs to root" bash -c '[ "$(stat -c %U /opt/mistral-vibe)" = root ]'

# uv serves the build alone, so the image keeps the tool and leaves uv out.
check "uv left out of the PATH" bash -lc '! command -v uv'

# Update checks keep the vendor default, which the environment hardens through its variables.
check "update checks left at the vendor default" bash -lc '[ -z "${VIBE_ENABLE_UPDATE_CHECKS:-}" ]'

# Telemetry keeps the vendor default, which the environment hardens through its variables.
check "telemetry left at the vendor default" bash -lc '[ -z "${VIBE_ENABLE_TELEMETRY:-}" ]'

# The tool's home keeps the vendor default while the state dir stays unset.
check "home left at the vendor default" bash -lc '[ -z "${VIBE_HOME:-}" ]'

# Report the results
reportResults
