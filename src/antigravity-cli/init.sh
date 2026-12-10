#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/hook.sh"

# Point the tool's home at the state dir, at build and at create, through a link, which is how
# the tool reaches a home of its own.
init_state() {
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
    # Link a home the tool has not created yet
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

init_main antigravity-cli "$@"
