#!/usr/bin/env bash
# Keep each feature's copy of the shared scripts identical to its source, by syncing them or by
# reporting the copies that drift.
set -euo pipefail

cd "$(dirname "$0")/.."
mode="${1:-}"
status=0

# Pair each shared script with the features that carry it
pairs=()
# Read which shared scripts each feature sources or ships
for feature in src/*/; do
  feature="${feature%/}"
  # Hand the library to every feature whose install script sources it
  if grep -q '/lib.sh"' "$feature/install.sh"; then pairs+=("lib/lib.sh $feature/lib.sh"); fi
  # Keep library copies to the features whose install script sources the library
  if [ "$mode" = --check ] && [ -f "$feature/lib.sh" ] && ! grep -q '/lib.sh"' "$feature/install.sh"; then
    echo "$feature/lib.sh is a library copy its feature doesn't source" >&2
    status=1
  fi
  # Hand the shared hook to every feature whose hook sources it
  if [ -f "$feature/init.sh" ] && grep -q '/hook.sh"' "$feature/init.sh"; then pairs+=("lib/hook.sh $feature/hook.sh"); fi
  # Keep hook copies to the features whose hook sources the shared hook
  if [ "$mode" = --check ] && [ -f "$feature/hook.sh" ] && ! grep -qs '/hook.sh"' "$feature/init.sh"; then
    echo "$feature/hook.sh is a hook copy its feature's hook doesn't source" >&2
    status=1
  fi
  # Hand the state-dir guard to every feature that ships one
  if [ -f "$feature/state-dir.sh" ]; then pairs+=("lib/state-dir.sh $feature/state-dir.sh"); fi
done

# Bring each copy up to date, or report the ones that drift in check mode
for pair in "${pairs[@]}"; do
  source="${pair% *}"
  copy="${pair#* }"
  # Compare the copy with its source in check mode
  if [ "$mode" = --check ]; then
    # Report a copy that drifts from its source
    if ! cmp -s "$source" "$copy"; then
      echo "$copy differs from $source; run lib/sync.sh" >&2
      status=1
    fi
  else
    # Overwrite the copy with its source
    cp "$source" "$copy"
  fi
done

# Confirm the count when every copy matches
if [ "$mode" = --check ] && [ "$status" -eq 0 ]; then echo "${#pairs[@]} copies match their source"; fi
exit "$status"
