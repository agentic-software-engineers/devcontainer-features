#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# agy is on the PATH of a login shell, which reads the feature's profile.
check "agy on PATH" bash -lc "command -v agy"

# agy reports its version.
check "agy version" bash -lc "agy --version"

# The binary belongs to root, so the tool stays at the release the build installed.
check "the binary belongs to root" bash -c '[ "$(stat -c %U /usr/local/bin/agy)" = root ]'
check "the tool's own updater is off" bash -lc '[ "$AGY_CLI_DISABLE_AUTO_UPDATE" = true ]'

# The tool's home keeps the vendor default when the state dir option is empty.
check "home left at the vendor default" bash -c '[ ! -L "$HOME/.gemini" ]'

# The editor extension runs the feature's binary from the slot it looks in.
check "the extension's slot links the feature's binary" bash -c '[ "$(readlink "$HOME/.gemini/bin/agy")" = /usr/local/bin/agy ]'
check "the extension's slot runs agy" bash -c '"$HOME/.gemini/bin/agy" --version'

# The tool's config arrives as a file the environment copies in, so the build leaves it to the environment.
check "the build leaves the settings to the environment" test ! -e /usr/local/etc/antigravity-cli/requested-settings.json

# Report the results
reportResults
