#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=lean
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Resolve releases from the project's git tags, and fetch the packages lake clones
PACKAGES+=(git)

# Resolve the request to a Lean release, and the elan that installs it with its archive.
resolve_version() {
  local elan
  tag="$(release_tag github leanprover/lean4 "$VERSION")"
  elan="$(release_tag github leanprover/elan latest)"
  log "with elan $elan"
  url="https://github.com/leanprover/elan/releases/download/$elan/elan-$(arch_name x86_64=x86_64 aarch64=aarch64)-unknown-linux-gnu.tar.gz"
  unverified="the release publishes no checksums"
}

# Install elan and the chosen Lean into their own tree, owned by the dev user so they can add the
# toolchains their projects name, then link its commands onto the PATH for every process.
install_program() {
  local init
  untar
  install -d -o "$_REMOTE_USER" -g "$(id -gn "$_REMOTE_USER")" "$FEATURE_ROOT/opt/lean"
  # Hand the installer to the dev user in a folder they can read
  init="$(mktemp -d)"
  chmod 0755 "$init"
  install -m 0755 "$tmp/elan-init" "$init/elan-init"
  as_user "ELAN_HOME=/opt/lean $init/elan-init -y --no-modify-path --default-toolchain 'leanprover/lean4:$tag'"
  rm -rf "${init:?}"
  link_bin /opt/lean/bin
}

# Write the login profile: the toolchains' home for shells that start from a fresh environment,
# and the build caches in the state dir when set.
profile() {
  echo 'export ELAN_HOME=/opt/lean'
  # Keep the build caches in the state dir when one is set
  if [ -n "$STATE_DIR" ]; then
    echo "export LAKE_CACHE_DIR=\"$STATE_DIR/lake\""
    echo "export MATHLIB_CACHE_DIR=\"$STATE_DIR/mathlib\""
  fi
}

# Confirm the toolchain runs for the dev user.
confirm() {
  as_user "export ELAN_HOME=/opt/lean; lean --version && lake --version"
}

feature_main
