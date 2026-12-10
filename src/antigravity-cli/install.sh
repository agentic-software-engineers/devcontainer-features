#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=antigravity-cli
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Resolve the latest release from the project's git tags
PACKAGES+=(git)

# Resolve the request to a release and its archive.
resolve_version() {
  tag="$(release_tag github google-antigravity/antigravity-cli "$VERSION" --bare)"
  url="https://github.com/google-antigravity/antigravity-cli/releases/download/$tag/agy_cli_linux_$(arch_name x86_64=x64 aarch64=arm64).tar.gz"
  unverified="the GitHub release carries no checksums, and the vendor's manifest covers only the latest release"
}

# Install the binary on the PATH under the tool's command name, owned by root.
install_program() {
  untar
  install_bin "$tmp/antigravity" as agy
}

# Write the login profile: the build owns the binary, so the tool's own updater stays off.
profile() {
  echo 'export AGY_CLI_DISABLE_AUTO_UPDATE=true'
}

# Link the tool's home at build too, as the dev user, so the image carries the redirect from
# the start and one script decides what may be replaced.
post_install() {
  # Link the home only when a state dir is set
  if [ -n "$STATE_DIR" ]; then
    as_user "$FEATURE_ROOT/usr/local/libexec/antigravity-cli/init.sh --build"
  fi
}

# Confirm the tool runs for the dev user.
confirm() {
  as_user "agy --version"
}

feature_main
