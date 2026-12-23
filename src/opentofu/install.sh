#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION
FEATURE=opentofu
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Name the oldest release with the files this feature installs
MIN_VERSION=1.6.3
# Resolve release lines from the project's git tags
PACKAGES+=(git)

# Resolve the request to a release, its archive and its checksum list.
resolve_version() {
  tag="$(release_tag github opentofu/opentofu "$VERSION")"
  local base="https://github.com/opentofu/opentofu/releases/download/$tag"
  # Name the assets by the bare version inside the tagged release
  url="$base/tofu_${tag#v}_linux_$(arch_name x86_64=amd64 aarch64=arm64).tar.gz"
  checksums="$base/tofu_${tag#v}_SHA256SUMS"
}

# Install the binary on the PATH.
install_program() {
  untar
  install_bin "$tmp/tofu"
}

# Confirm the tool runs from the PATH, checking its version offline.
confirm() {
  tofu version
}

feature_main
