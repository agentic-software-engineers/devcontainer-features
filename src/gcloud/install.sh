#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=gcloud
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|[0-9]+(\.[0-9]+){0,2})$'
# Name the oldest release published under the package name this feature installs
MIN_VERSION=371.0.0
# Name the vendor's signed package repository, its signing key and the package of the core CLI
REPOSITORY=https://packages.cloud.google.com/apt
KEYRING=/etc/apt/keyrings/google-cloud-cli.asc
PACKAGE=google-cloud-cli

# Trust the vendor's signing key for its repository alone, and read the repository's index.
add_repository() {
  install -d -m 0755 "$FEATURE_ROOT$(dirname "$KEYRING")"
  curl -fsSL "$REPOSITORY/doc/apt-key.gpg" -o "$FEATURE_ROOT$KEYRING"
  chmod 0644 "$FEATURE_ROOT$KEYRING"
  write_file "/etc/apt/sources.list.d/$PACKAGE.sources" "Types: deb
URIs: $REPOSITORY
Suites: cloud-sdk
Components: main
Signed-By: $KEYRING
"
  apt-get update
}

# Print the releases of the package the repository offers, as bare version numbers.
releases() {
  apt-cache madison "$PACKAGE" | awk -F'|' '{ gsub(/ /, "", $2); print $2 }' \
    | sed -n 's/^\([0-9]*\.[0-9]*\.[0-9]*\)-0$/\1/p' | sort -uV
}

# Resolve the request to a release from the repository's signed index: the newest release, the
# newest of a line, or an exact release the index carries.
resolve_version() {
  local offered
  add_repository
  offered="$(releases)"
  # Narrow the releases to the exact one requested, and leave every release for latest
  if [[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    offered="$(grep -xF "$VERSION" <<<"$offered" || true)"
  elif [ "$VERSION" != latest ]; then
    # Narrow the releases to the requested line
    offered="$(grep -E "^${VERSION//./\\.}\." <<<"$offered" || true)"
  fi
  tag="$(tail -n1 <<<"$offered")"
  [ -n "$tag" ] || die "the repository offers no release for '$VERSION'"
  delegated="apt checks the package against the repository's signed index"
}

# Install the core CLI from the repository, with its commands on the PATH.
install_program() {
  apt_install "$PACKAGE=$tag-0"
}

# Write the login profile: the config and sign-in in the state dir, when set.
profile() {
  # Keep the config and sign-in in the state dir when one is set
  if [ -n "$STATE_DIR" ]; then echo "export CLOUDSDK_CONFIG=\"$STATE_DIR\""; fi
}

# Confirm the tool runs from the PATH, checking its version offline.
confirm() {
  gcloud version
}

feature_main
