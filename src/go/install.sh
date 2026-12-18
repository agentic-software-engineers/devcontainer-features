#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=go
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|1\.[0-9]+(\.[0-9]+)?)$'

# Find a release in the index: the newest of a line, or an exact one that exists.
find_release() {
  local pattern="$1" query="$2" index
  index="$(curl -fsSL "https://go.dev/dl/?mode=json$query")" || return 0
  # Search a here-string, so stopping at the first match ends the search cleanly
  grep -m1 -oP "\"version\":\s*\"\K$pattern(?=\")" <<< "$index" || true
}

# Resolve the channel or release line to a release and its checksum.
resolve_version() {
  local pattern
  # Follow the release pointer for the latest release, and search the index for any other
  if [ "$VERSION" = latest ]; then
    # Read the newest release from the pointer's first line
    tag="$(curl -fsSL "https://go.dev/VERSION?m=text" | head -n1 || true)"
  else
    # Match the exact release, or the newest in the line, whose patch number sets it apart
    # from previews
    pattern="go${VERSION//./\\.}"
    # Widen a release line to every patch release in it
    if [[ "$VERSION" != *.*.* ]]; then pattern="$pattern\\.[0-9]+"; fi
    # Look among the supported releases first
    tag="$(find_release "$pattern" "")"
    # Fall back to the full history when the supported releases miss the version
    if [ -z "$tag" ]; then tag="$(find_release "$pattern" "&include=all")"; fi
  fi
  [[ "$tag" =~ ^go1\.[0-9]+\.[0-9]+$ ]] || die "could not resolve version '$VERSION'"
  url="https://dl.google.com/go/$tag.linux-$(arch_name x86_64=amd64 aarch64=arm64).tar.gz"
  checksum="$url.sha256"
}

# Place the toolchain in its own tree, with its commands on the PATH.
install_program() {
  unpack /opt/go
  link_bin /opt/go/bin
}

# Write the login profile: the paths of installed tools and caches, in the state dir when set.
profile() {
  # Keep installed tools and caches in the state dir when one is set
  if [ -n "$STATE_DIR" ]; then
    echo "export GOPATH=\"$STATE_DIR\""
    echo "export GOCACHE=\"$STATE_DIR/cache\""
    echo "export PATH=\"$STATE_DIR/bin:\$PATH\""
  else
    # Put the default folder of installed tools on the PATH
    echo 'export PATH="$HOME/go/bin:$PATH"'
  fi
}

# Confirm the toolchain runs from the PATH.
confirm() {
  go version
}

feature_main
