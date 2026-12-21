#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION
FEATURE=incus
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Name the oldest release with the files this feature installs
MIN_VERSION=6.23.0
# Resolve the latest release from the project's git tags
PACKAGES+=(git)

# Resolve the request to a release, its client binary and its checksum list.
resolve_version() {
  tag="$(release_tag github lxc/incus "$VERSION")"
  local base="https://github.com/lxc/incus/releases/download/$tag"
  url="$base/bin.linux.incus.$(arch_name x86_64=x86_64 aarch64=aarch64)"
  checksums="$base/checksums.txt"
}

# Install the client on the PATH under the tool's name.
install_program() {
  install_bin "$tmp/$asset" as incus
}

feature_main
