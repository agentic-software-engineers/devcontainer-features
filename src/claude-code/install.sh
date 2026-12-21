#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION, STATEDIR
FEATURE=claude-code
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|stable|[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?)$'

# Hand the requested version to the vendor installer, which fetches and checks the tool itself.
resolve_version() {
  tag="$VERSION"
  delegated="the vendor installer checks each download against its release manifest"
}

# Run the vendor installer as the dev user, who owns the result.
install_program() {
  as_user "curl -fsSL https://claude.ai/install.sh | bash -s -- '$VERSION'"
}

# Write the login profile: the tool's PATH and the state dir when set.
profile() {
  echo 'export PATH="$HOME/.local/bin:$PATH"'
  # Keep the tool's config in the state dir when one is set
  if [ -n "$STATE_DIR" ]; then echo "export CLAUDE_CONFIG_DIR=\"$STATE_DIR\""; fi
}

# Confirm the tool runs for the dev user.
confirm() {
  as_user "claude --version"
}

feature_main
