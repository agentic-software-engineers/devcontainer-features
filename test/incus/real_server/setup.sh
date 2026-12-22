#!/bin/bash
# Serve a real Incus server on the CI runner and hand the real_server scenario a trust token, so
# the client in the test container connects to it over mTLS.
set -euo pipefail

ZABBLY_FINGERPRINT=4EFC590696CB15B87C73A3AD82CC8797C838DCFD
KEYRING=/etc/apt/keyrings/zabbly.asc
TOKEN="$(dirname "$0")/token"

# Trust Zabbly's package key when the file holds exactly that one key.
trust_key() {
  local key keys
  key="$(mktemp)"
  curl -fsSL https://pkgs.zabbly.com/key.asc -o "$key"
  keys="$(gpg --show-keys --with-colons "$key")"
  # Accept a key file with a single primary key
  if [ "$(grep -c '^pub:' <<<"$keys")" != 1 ]; then
    echo "the Zabbly key file needs exactly one key" >&2
    exit 1
  fi
  # Accept the key that carries the published fingerprint
  if ! grep -qx "fpr:::::::::${ZABBLY_FINGERPRINT}:" <<<"$keys"; then
    echo "the Zabbly key needs the fingerprint $ZABBLY_FINGERPRINT" >&2
    exit 1
  fi
  sudo install -D -m 0644 "$key" "$KEYRING"
}

# Install the server from Zabbly's stable repository.
install_server() {
  sudo tee /etc/apt/sources.list.d/zabbly-incus-stable.sources > /dev/null <<SOURCES
Enabled: yes
Types: deb
URIs: https://pkgs.zabbly.com/incus/stable
Suites: $(. /etc/os-release && echo "$VERSION_CODENAME")
Components: main
Architectures: $(dpkg --print-architecture)
Signed-By: $KEYRING
SOURCES
  sudo apt-get update
  sudo apt-get install -y --no-install-recommends incus
}

# Listen on every IPv4 address, so the token names the Docker bridge the container reaches, and
# write a single-use trust token for the scenario.
start_server() {
  sudo incus admin init --auto --network-address=0.0.0.0 --network-port=8443
  local token
  token="$(sudo incus config trust add --quiet ci-client)"
  printf '%s\n' "$token" > "$TOKEN"
}

trust_key
install_server
start_server
