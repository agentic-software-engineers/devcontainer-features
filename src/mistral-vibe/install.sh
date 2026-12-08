#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Options (uppercased by the CLI): VERSION, STATEDIR.
FEATURE=mistral-vibe
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed.
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Resolve the latest release from the project's git tags.
PACKAGES+=(git)

# Resolve the request to a release, and the uv that installs it with its archive and checksum.
resolve_version() {
  local uv
  tag="$(release_tag github mistralai/mistral-vibe "$VERSION" --bare)"
  uv="$(release_tag github astral-sh/uv latest --bare)"
  log "with uv $uv"
  url="https://github.com/astral-sh/uv/releases/download/$uv/uv-$(arch_name x86_64=x86_64-unknown-linux-gnu aarch64=aarch64-unknown-linux-gnu).tar.gz"
  checksum="$url.sha256"
}

# Install the package with the Python it runs on into a tree of its own, owned by root, and
# link its commands onto the PATH. uv serves the build alone and checks each download against
# the index's hashes.
install_program() {
  local tree="$FEATURE_ROOT/opt/mistral-vibe"
  untar
  UV_TOOL_DIR="$tree/tools" UV_TOOL_BIN_DIR="$tree/bin" UV_PYTHON_INSTALL_DIR="$tree/python" UV_NO_CACHE=1 \
    "$tmp/uv" tool install --python 3.14 "mistral-vibe==$tag"
  link_bin /opt/mistral-vibe/bin vibe vibe-acp
}

# Write the login profile: the build owns the tree, so the tool's own updater stays off, and
# the tool's home is the state dir when set.
profile() {
  echo 'export VIBE_ENABLE_AUTO_UPDATE=false'
  if [ -n "$STATE_DIR" ]; then echo "export VIBE_HOME=\"$STATE_DIR\""; fi
}

# Confirm the tool runs for the dev user.
confirm() {
  as_user "vibe --version"
}

feature_main
