#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Options (uppercased by the CLI): VERSION, STATEDIR.
FEATURE=gemini-cli
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed.
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Resolve the latest release from the project's git tags.
PACKAGES+=(git)
# The tool's searches rely on ripgrep.
PACKAGES+=(ripgrep)

# Resolve the request to a release, whose package npm fetches and checks itself.
resolve_version() {
  tag="$(release_tag github google-gemini/gemini-cli "$VERSION" --bare)"
  delegated="npm checks the package against the registry's integrity hash"
}

# Install the package into a tree of its own, with the Node the node feature brings, and link its
# command onto the PATH.
install_program() {
  command -v npm >/dev/null || die "installing needs npm, which the node feature brings"
  npm install --global --prefix "$FEATURE_ROOT/opt/gemini-cli" --cache "$tmp/npm" \
    --ignore-scripts --no-audit --no-fund --no-update-notifier "@google/gemini-cli@$tag"
  link_bin /opt/gemini-cli/bin gemini
}

# Write the login profile: the tool's home in the state dir, when set.
profile() {
  if [ -n "$STATE_DIR" ]; then echo "export GEMINI_CLI_HOME=\"$STATE_DIR\""; fi
}

# Confirm the tool runs for the dev user.
confirm() {
  as_user "gemini --version"
}

feature_main
