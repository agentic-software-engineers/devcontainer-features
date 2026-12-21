#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=mistral-vibe
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Resolve uv's latest release from its git tags
PACKAGES+=(git)

# Resolve uv, its archive and its checksum. The package index resolves the tool's own release,
# so the request always lands on a release the index publishes.
resolve_version() {
  local uv
  tag="${VERSION#v}"
  uv="$(release_tag github astral-sh/uv latest --bare)"
  log "with uv $uv"
  url="https://github.com/astral-sh/uv/releases/download/$uv/uv-$(arch_name x86_64=x86_64-unknown-linux-gnu aarch64=aarch64-unknown-linux-gnu).tar.gz"
  checksum="$url.sha256"
}

# Name the package as the index resolves it: the newest release, the newest of a line, or one
# exact release.
requirement() {
  # Ask for the newest release, a line's newest, or the exact release
  case "$tag" in
    latest) echo "mistral-vibe" ;;
    *.*.*) echo "mistral-vibe==$tag" ;;
    *) echo "mistral-vibe==$tag.*" ;;
  esac
}

# Install the package with the Python it runs on into a tree of its own, owned by root, and
# link its commands onto the PATH. uv serves the build alone and checks each download against
# the index's hashes.
install_program() {
  local tree="$FEATURE_ROOT/opt/mistral-vibe"
  untar
  UV_TOOL_DIR="$tree/tools" UV_TOOL_BIN_DIR="$tree/bin" UV_PYTHON_INSTALL_DIR="$tree/python" UV_NO_CACHE=1 \
    "$tmp/uv" tool install --python 3.14 "$(requirement)"
  link_bin /opt/mistral-vibe/bin vibe vibe-acp
}

# Write the login profile: the tool's home in the state dir, when set.
profile() {
  # Keep the tool's home in the state dir when one is set
  if [ -n "$STATE_DIR" ]; then
    echo "export VIBE_HOME=\"$STATE_DIR\""
  fi
}

# Confirm the tool runs for the dev user.
confirm() {
  as_user "vibe --version"
}

feature_main
