#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=codex
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?)$'

# Install bubblewrap, which the tool's sandbox runs from the PATH, and ripgrep, which its searches
# rely on
PACKAGES+=(bubblewrap ripgrep)

# Hand the requested version to the vendor installer, which fetches and checks the tool itself.
resolve_version() {
  tag="$VERSION"
  delegated="the vendor installer checks each archive against its release digest"
}

# Run the vendor installer as the dev user, keeping the binary apart from the state dir, then tidy
# the session folders the installer's run of the tool made.
install_program() {
  local codex_env='PATH="$HOME/.local/bin:$PATH" CODEX_HOME="$HOME/.local/share/codex" CODEX_NON_INTERACTIVE=1'
  as_user "curl -fsSL https://chatgpt.com/codex/install.sh | $codex_env sh -s -- --release '$VERSION'"
  as_user 'rm -rf "$HOME/.local/share/codex"/tmp/arg0*'
}

# Write the login profile: the tool's PATH and the chosen state dir.
profile() {
  echo 'export PATH="$HOME/.local/bin:$PATH"'
  # Keep the tool's home in the state dir when one is set
  if [ -n "$STATE_DIR" ]; then echo "export CODEX_HOME=\"$STATE_DIR\""; fi
}

# Confirm the tool runs for the dev user, then tidy the session folders that run made, so the image
# hands the tool's first start a home with folders of its own alone.
confirm() {
  as_user 'codex --version && rm -rf "${CODEX_HOME:-$HOME/.codex}"/tmp/arg0*'
}

feature_main
