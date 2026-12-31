#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/hook.sh"

init_main gitea-cli "$@"
