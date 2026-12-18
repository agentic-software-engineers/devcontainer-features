#!/usr/bin/env bash
# Read the logs of a VS Code server that a client opened, and require each named extension to have
# activated, the extension host to have kept running, and each extension's own log to hold no error.
set -euo pipefail

logs="${1:?usage: extensions-check.sh <logs dir> <extension id>...}"
shift

problems=0
checked=0

# Name a problem on standard error and count it.
problem() {
  echo "$1" >&2
  problems=$((problems + 1))
}

# Gather the extension host logs of every host the server started
hosts=("$logs"/exthost*/remoteexthost.log)
# Read a server whose extension host never started as one without any activation
if [ ! -e "${hosts[0]}" ]; then hosts=(/dev/null); fi

# Check each named extension in the extension host's records and in its own logs
for id in "$@"; do
  checked=$((checked + 1))
  # Name an extension the host never activated
  if ! grep -qF "ExtensionService#_doActivateExtension $id," "${hosts[@]}"; then
    problem "$id: did not activate"
  fi
  # Name an extension whose activation threw
  if grep -qF "[error] Activating extension $id failed" "${hosts[@]}"; then
    problem "$id: failed to activate"
  fi
  # Name each error line in the extension's own logs
  while IFS= read -r line; do
    problem "$id: logs an error: $line"
  done < <(cat "$logs"/exthost*/"$id"/*.log 2>/dev/null | grep -F '[error]' || true)
done

# Name each extension host exit other than a clean one
while IFS= read -r line; do
  problem "the extension host exited: $line"
done < <(grep -ohE '<[0-9]+> Extension Host Process exited with code: .*' "$logs/remoteagent.log" 2>/dev/null \
  | grep -vF 'code: 0, signal: null.' || true)

echo "$checked extensions checked"
[ "$problems" -eq 0 ]
