#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=sops
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Name the oldest release with the files this feature installs
MIN_VERSION=3.8.0
# Resolve the latest release from the project's git tags
PACKAGES+=(git)

# Resolve the request to a release, its binary and its checksum list.
resolve_version() {
  tag="$(release_tag github getsops/sops "$VERSION")"
  local base="https://github.com/getsops/sops/releases/download/$tag"
  url="$base/sops-$tag.linux.$(arch_name x86_64=amd64 aarch64=arm64)"
  checksums="$base/sops-$tag.checksums.txt"
}

# Install the binary on the PATH under the tool's name.
install_program() {
  install_bin "$tmp/$asset" as sops
}

# Point the tool at the key in the state dir, when one is set.
profile() {
  # Name the key file when a state dir holds it
  if [ -n "$STATE_DIR" ]; then echo "export SOPS_AGE_KEY_FILE=\"$STATE_DIR/keys.txt\""; fi
}

# Confirm the tool runs from the PATH, checking its version offline.
confirm() {
  sops --version --disable-version-check
}

feature_main
