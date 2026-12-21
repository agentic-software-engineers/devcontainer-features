#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/hook.sh"

# Prepare the tool's home and the editor extension's binary, at build and at create.
init_state() {
  link_home
  link_binary
}

# Point the tool's home at the state dir through a link, which is how the tool reaches a home of
# its own.
link_home() {
  local link target
  # Act only when a state dir is set
  [ -n "$STATE_DIR" ] || return 0

  link="$HOME/.gemini"

  # Use the state dir directly when it is the tool's home itself
  if [ "$STATE_DIR" -ef "$link" ]; then
    return 0
  fi

  # Check for a link first, which also catches one whose target is gone
  if [ -L "$link" ]; then
    target="$(readlink "$link")"
    # Compare resolved targets, so any spelling of the state dir counts as ours
    if [ "$(readlink -f "$link")" = "$(readlink -f "$STATE_DIR")" ]; then
      ln -sfn "$STATE_DIR" "$link"
    # Repoint a link whose target is gone
    elif [ ! -e "$link" ]; then
      echo "antigravity-cli: $link pointed at $target, which is not there; pointing it at $STATE_DIR" >&2
      ln -sfn "$STATE_DIR" "$link"
    else
      # Respect a link the user pointed elsewhere
      echo "antigravity-cli: $link already links to $target, leaving it in place" >&2
    fi
  elif [ ! -e "$link" ]; then
    # Link the home ahead of the tool's first run
    ln -sfn "$STATE_DIR" "$link"
  elif [ -d "$link" ] && [ -z "$(ls -A "$link")" ]; then
    # Replace an empty home with the link
    rmdir "$link"
    ln -sfn "$STATE_DIR" "$link"
  else
    # Keep the user's own files in place and show how to move them
    echo "antigravity-cli: keeping the existing $link; move its contents into $STATE_DIR to persist them" >&2
  fi
}

# Link the feature's binary into the slot the editor extension runs it from, so the extension
# starts the release the build installed.
link_binary() {
  local slot="$HOME/.gemini/bin/agy" binary="$FEATURE_ROOT/usr/local/bin/agy"
  mkdir -p "${slot%/*}"
  # Repoint a link of ours, or one whose target is gone
  if [ -L "$slot" ] && { [ "$(readlink -f "$slot")" = "$(readlink -f "$binary")" ] || [ ! -e "$slot" ]; }; then
    ln -sfn "$binary" "$slot"
  # Link an empty slot
  elif [ ! -e "$slot" ] && [ ! -L "$slot" ]; then
    ln -s "$binary" "$slot"
  else
    # Keep a binary the user put there
    echo "antigravity-cli: keeping the existing $slot" >&2
  fi
}

init_main antigravity-cli "$@"
