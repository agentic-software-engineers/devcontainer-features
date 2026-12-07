#!/usr/bin/env bash
# The create-time sequence every feature's hook shares, carried unchanged by each feature. A hook
# defines what's its own in init_state, then runs init_main.

# Locate the root the system paths hang from, which only the library's tests move
FEATURE_ROOT="${_FEATURE_TEST_ROOT:-}"

# Prepare the state dir the build recorded, then run the hook's own part.
init_main() {
  local record profile
  FEATURE="$1"
  shift
  # Keep everything the hook creates private to the dev user
  umask 0077
  record="$FEATURE_ROOT/usr/local/etc/$FEATURE/state-dir"
  profile="$FEATURE_ROOT/etc/profile.d/$FEATURE.sh"
  STATE_DIR=""
  # Take the state dir the build recorded
  if [ -r "$record" ]; then STATE_DIR="$(cat "$record")"; fi
  # Read the feature's settings
  # shellcheck source=/dev/null  # each feature writes its own profile
  if [ -r "$profile" ]; then . "$profile"; fi
  # Prepare the state dir when the feature keeps one
  if [ -n "$STATE_DIR" ]; then
    mkdir -p "$STATE_DIR"
    # Warn when the state dir sits on the container filesystem, since a volume keeps it across
    # rebuilds, and stay quiet at build, which has no volume yet
    if [ "${1:-}" != --build ] && [ "$(stat -c %d "$STATE_DIR")" = "$(stat -c %d /)" ]; then
      echo "$FEATURE: $STATE_DIR is on the container filesystem; mount a volume there to keep it across rebuilds" >&2
    fi
  fi
  # Run the hook's own part when it defines one
  if declare -F init_state >/dev/null; then init_state "$@"; fi
}

# Keep the shared steps the same for every hook
readonly -f init_main
