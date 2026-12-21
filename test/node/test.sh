#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# node is on the PATH of a login shell and reports its version.
check "node on PATH" bash -lc "command -v node"
check "node version" bash -lc "node --version"
# The default channel installs an LTS line, which an even major marks.
check "default resolved an LTS line" bash -lc "node --version | grep -qE '^v[0-9]*[02468]\.'"
# npm and npx are on the PATH, and nvm runs in a login shell.
check "npm on PATH" bash -lc "command -v npm"
check "npx on PATH" bash -lc "command -v npx"
check "nvm in a login shell" bash -lc "nvm --version"

# The runtime lives in nvm's tree, its current version linked onto the PATH.
for cmd in node npm npx; do
  check "$cmd links into nvm's current version" bash -c "[ \"\$(readlink /usr/local/bin/$cmd)\" = /opt/nvm/current/bin/$cmd ]"
done
check "the container names nvm's home" bash -c '[ "$NVM_DIR" = /opt/nvm ]'
check "a bare process runs node" bash --noprofile --norc -c 'node --version'
check "Node lives outside the home" bash -c '[ ! -e "$HOME/.nvm" ]'
# Global packages live with their Node version, so npm uses that version's prefix.
check "npm uses the Node version's prefix" bash -lc '[ -z "${NPM_CONFIG_PREFIX:-}" ] && [ "$(npm prefix -g)" = "$(readlink -f /opt/nvm/current)" ]'
# The tool's config arrives as a file the environment copies in, so the build leaves it to the environment.
check "the build leaves the config to the environment" test ! -e /usr/local/etc/node/requested-npmrc
# npm reads its global config from the system's config dir, whichever Node version is current.
check "npm reads its global config from /etc" bash -lc '[ "$(npm config get globalconfig)" = /etc/npmrc ]'

# Set up a project whose postinstall leaves a marker, which shows whether npm runs install scripts
project="$(mktemp -d)"
cat > "$project/package.json" <<'EOF'
{
  "name": "probe",
  "version": "1.0.0",
  "scripts": { "postinstall": "touch ran" }
}
EOF

# The feature keeps npm's own defaults, which the environment hardens through its variables.
check "npm keeps its own default" bash -lc '[ -z "${NPM_CONFIG_IGNORE_SCRIPTS:-}" ]'
check "npm install runs the postinstall" bash -lc "cd '$project' && npm install --offline --no-audit --no-fund >/dev/null && [ -e ran ]"

# Report the results
reportResults
