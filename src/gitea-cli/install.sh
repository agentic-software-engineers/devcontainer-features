#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=gitea-cli
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Name the oldest release with the files this feature installs
MIN_VERSION=1.0.0
# Resolve release lines from the project's git tags
PACKAGES+=(git)

# Resolve the request to a release, its binary and its checksum list.
resolve_version() {
  tag="$(release_tag gitea.com gitea/cli "$VERSION")"
  local base="https://gitea.com/gitea/cli/releases/download/$tag"
  # Name the asset by the bare version inside the tagged release
  url="$base/gitea-cli-${tag#v}-linux-$(arch_name x86_64=amd64 aarch64=arm64)"
  checksums="$base/checksums.txt"
}

# Install the binary on the PATH under the tool's name.
install_program() {
  install_bin "$tmp/$asset" as gt
}

# Write the login profile: the config and sign-in in the state dir, when set.
profile() {
  # Keep the config and sign-in in the state dir when one is set
  if [ -n "$STATE_DIR" ]; then echo "export GITEA_CLI_CONFIG_DIR=\"$STATE_DIR\""; fi
}

# Confirm the tool runs from the PATH, checking its version offline.
confirm() {
  gt --version
}

feature_main
