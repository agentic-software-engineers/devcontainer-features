#!/usr/bin/env bash
# Keep every feature's description and icon equal to its line in the README, which names each feature once, with an
# Icon cell that is empty or one 40 px wide mark from simple-icons, the one customizations.ase.icon names.
set -euo pipefail

root="${1:-$(cd "$(dirname "$0")/.." && pwd)}"
command -v jq >/dev/null || { echo "the README check needs jq" >&2; exit 1; }

readme="$root/README.md"
# Read an absent README as an empty one, so every feature is named as missing
if [ ! -f "$readme" ]; then readme=/dev/null; fi

problems=0
checked=0
# The Icon cell: empty, or one simple-icons mark 40 px wide, in its default colour or white on dark pages
icon='(<img src="https://cdn\.simpleicons\.org/([a-z0-9]+)(/_/white)?" alt="" width="40">)?'

# Compare each feature's description and icon with its row, found by the image the row names
for path in "$root"/src/*/devcontainer-feature.json; do
  checked=$((checked + 1))
  id="$(basename "$(dirname "$path")")"
  image="\\| \`ghcr\\.io/agentic-software-engineers/devcontainer-features/$id\` \\|"
  row="\\| $icon \\| [^|]+ \\| (.+) $image"
  # Name a feature the README leaves out
  if ! grep -qE "^\\| .* $image" "$readme"; then
    echo "src/$id: needs a README row" >&2
    problems=$((problems + 1))
  elif ! grep -qE "^$row" "$readme"; then
    # Name a feature whose Icon cell holds anything else
    echo "src/$id: the Icon cell is empty or one 40 px simple-icons mark" >&2
    problems=$((problems + 1))
  elif [ "$(jq -r '.description // ""' "$path")" != "$(sed -nE "s#^$row.*#\\4#p" "$readme" | head -n1)" ]; then
    # Name a feature whose description differs from its row
    echo "src/$id: the description differs from its README line" >&2
    problems=$((problems + 1))
  elif [ "$(jq -r '.customizations.ase.icon // ""' "$path")" != "$(sed -nE "s#^$row.*#\\2#p" "$readme" | head -n1)" ]; then
    # Name a feature whose Icon cell shows another mark than customizations.ase.icon
    echo "src/$id: the Icon cell differs from customizations.ase.icon" >&2
    problems=$((problems + 1))
  fi
done

echo "$checked features checked"
[ "$problems" -eq 0 ]
