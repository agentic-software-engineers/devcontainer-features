#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=lean
VERSION="$(option VERSION 4.37.1)"
# Name the elan release that installs the toolchain, checked against its committed digest
ELAN_VERSION="v4.5.0"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Resolve release lines from the project's git tags, unpack the toolchain's archive, and fetch the
# packages lake clones
PACKAGES+=(git zstd)

# Resolve the request to a Lean release and the toolchain archive elan installs for it, from the
# project's GitHub release.
resolve_version() {
  tag="$(release_tag github leanprover/lean4 "$VERSION")"
  url="https://github.com/leanprover/lean4/releases/download/$tag/lean-${tag#v}-$(arch_name x86_64=linux aarch64=linux_aarch64).tar.zst"
  digests="github leanprover/lean4"
}

# Install elan and the chosen Lean into their own tree, owned by the dev user so they can add the
# toolchains their projects name, then link its commands onto the PATH for every process. The
# toolchain lands where elan keeps the release it names, so elan takes it as installed.
install_program() {
  local init
  install -d -o "$_REMOTE_USER" -g "$(id -gn "$_REMOTE_USER")" "$FEATURE_ROOT/opt/lean"
  unpack "/opt/lean/toolchains/leanprover--lean4---$tag"
  log "with elan $ELAN_VERSION"
  # Hand the installer to the dev user in a folder they can read
  init="$(mktemp -d)"
  chmod 0755 "$init"
  download_verified "github leanprover/elan" \
    "https://github.com/leanprover/elan/releases/download/$ELAN_VERSION/elan-$(arch_name x86_64=x86_64 aarch64=aarch64)-unknown-linux-gnu.tar.gz" \
    "$tmp/elan.tar.gz"
  tar -xzf "$tmp/elan.tar.gz" -C "$init" --no-same-owner elan-init
  chmod 0755 "$init/elan-init"
  chown -R "$_REMOTE_USER:$(id -gn "$_REMOTE_USER")" "$FEATURE_ROOT/opt/lean"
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
