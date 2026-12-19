#!/usr/bin/env bash
# Read the logs of a VS Code server that a client opened, and require each named extension to have
# activated, the extension host to have kept running, and each extension's own log to hold no error.
set -euo pipefail

logs="${1:?usage: extensions-check.sh <logs dir> <extension id>... [--on-command <extension id>...]}"
shift

started=()
on_command=()
# Split the extensions into those a client's start activates and those that start on a command alone
for arg in "$@"; do
  # Take the ids after the flag as extensions that start on a command
  if [ "$arg" = --on-command ]; then
    list=on_command
  # Add an id after the flag to the extensions that start on a command
  elif [ "${list:-}" = on_command ]; then
    on_command+=("$arg")
  else
    # Add any other id to the extensions a start activates
    started+=("$arg")
  fi
done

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

# Print a text in lower case, so ids compare in any casing.
lower() { tr '[:upper:]' '[:lower:]'; }

# Read the extension host's records once, in lower case
records="$(cat "${hosts[@]}" | lower)"

# Print the own logs of an extension, whose folder carries its id in any casing.
own_logs() {
  local dir
  # Look through the folders of every extension host
  for dir in "$logs"/exthost*/*/; do
    # Read the folder whose name is the extension's id
    if [ "$(basename "$dir" | lower)" = "$(echo "$1" | lower)" ]; then
      cat "$dir"*.log 2>/dev/null || true
    fi
  done
}

# Check each named extension in the extension host's records and in its own logs
for id in "${started[@]}" "${on_command[@]}"; do
  checked=$((checked + 1))
  key="$(echo "$id" | lower)"
  # Name an extension the host never activated, when a client's start activates it
  if [[ " ${started[*]} " == *" $id "* ]] && ! grep -qF "extensionservice#_doactivateextension $key," <<< "$records"; then
    problem "$id: did not activate"
  fi
  # Name an extension whose activation threw
  if grep -qF "[error] activating extension $key failed" <<< "$records"; then
    problem "$id: failed to activate"
  fi
  # Name each error line in the extension's own logs
  while IFS= read -r line; do
    problem "$id: logs an error: $line"
  done < <(own_logs "$id" | grep -F '[error]' || true)
done

# Name each extension host exit other than a clean one
while IFS= read -r line; do
  problem "the extension host exited: $line"
done < <(grep -ohE '<[0-9]+> Extension Host Process exited with code: .*' "$logs/remoteagent.log" 2>/dev/null \
  | grep -vF 'code: 0, signal: null.' || true)

echo "$checked extensions checked"
[ "$problems" -eq 0 ]
