#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=bend
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Resolve release lines from the project's git tags
PACKAGES+=(git)

# Resolve the request to a release and its archive.
resolve_version() {
  tag="$(release_tag github bendlang/bend "$VERSION" --bare)"
  url="https://github.com/bendlang/bend/releases/download/v$tag/bend-$tag-linux-$(arch_name x86_64=x64 aarch64=arm64).tar.gz"
  unverified="the release publishes no checksums, and the vendor's installer checks the newest release alone"
}

# Unpack the release into a tree of its own, owned by root, where the binary finds the library
# and the guide beside it, and link the command onto the PATH.
install_program() {
  unpack /opt/bend
  chmod 0755 "$FEATURE_ROOT/opt/bend/bin/bend"
  link_bin /opt/bend/bin bend
}

# Link the tool's home at build too, as the dev user, so the image carries the redirect from
# the start and one script decides what may be replaced.
post_install() {
  # Link the home where a state dir is set
  if [ -n "$STATE_DIR" ]; then
    as_user "$FEATURE_ROOT/usr/local/libexec/bend/init.sh --build"
  fi
}

# Confirm the tool runs for the dev user, with its daily look for a newer release switched off.
confirm() {
  as_user "BEND_NO_TELEMETRY=1 bend version"
}

feature_main
