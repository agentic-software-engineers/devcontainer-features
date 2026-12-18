#!/usr/bin/env bash
# Keep every feature's o3s metadata in one shape: lists of entries that each carry a name and
# a description, plus the fields their kind needs, and files that land in the tool's admin layer
# with their content in a file inside the feature folder. The hosts sit in one list for each
# phase that reaches them, the build and the run.
set -euo pipefail

root="${1:-$(cd "$(dirname "$0")/.." && pwd)}"
command -v jq >/dev/null || { echo "the o3s check needs jq" >&2; exit 1; }
command -v python3 >/dev/null || { echo "the o3s check needs python3" >&2; exit 1; }

problems=0
checked=0
# Check each feature's o3s section
for path in "$root"/src/*/devcontainer-feature.json; do
  checked=$((checked + 1))
  feature="src/$(basename "$(dirname "$path")")"
  # Name a missing section, a section out of shape, every entry that misses a field its kind needs
  # beside its name and description, and each file that lands where the tool can write
  found="$(jq -r --arg feature "$feature" '
    .customizations.o3s as $o3s
    | {build: ["ports"], run: ["ports"], env: ["value"], files: ["target", "contentFile"]} as $needs
    | if $o3s == null then "\($feature): needs an o3s section"
      else
        ($o3s | keys_unsorted[] | select($needs[.] == null)
          | "\($feature): \(.) sits beside the sections build, run, env and files"),
        ($needs | to_entries[] | .key as $kind | .value as $fields | ($o3s[$kind] // []) as $entries
          | if ($entries | type) != "array" then "\($feature): \($kind) must be a list"
            else $entries | to_entries[] | .key as $i | .value as $entry
              | (["name", "description"] + $fields)[]
              | select(($entry[.] // "") | . == "" or . == [] or . == 0 or . == false)
              | "\($feature): \($kind)[\($i)] needs a \(.)"
            end),
        (($o3s.files // []) | if type == "array" then to_entries[] else empty end
          | select((.value.target // "") | tostring | contains("${stateDir}"))
          | "\($feature): files[\(.key)] targets the state dir, which the tool can write")
      end' "$path")"
  dir="$(dirname "$path")"
  dir_real="$(realpath -- "$dir")"
  # Check each content file stays inside the feature folder, is there and parses in its format
  while IFS=$'\t' read -r i file; do
    # Resolve the path from the feature folder, so an absolute path keeps its own root
    resolved="$(cd "$dir" && realpath -m -- "$file")"
    problem=""
    # Name the first rule the file misses, in the order containment, presence, format
    case "$resolved" in
      "$dir_real"/*)
        # Require the file, then read its format from its extension
        if [ ! -f "$resolved" ]; then
          problem="needs its contentFile $file in the feature folder"
        elif [[ "$file" == *.json ]]; then
          # Parse JSON settings as an object
          jq -e 'type == "object"' "$resolved" >/dev/null 2>&1 || problem="needs its contentFile to parse as JSON"
        elif [[ "$file" == *.toml ]]; then
          # Parse TOML settings
          python3 -I -c 'import sys, tomllib; tomllib.load(open(sys.argv[1], "rb"))' "$resolved" 2>/dev/null \
            || problem="needs its contentFile to parse as TOML"
        elif [ ! -s "$resolved" ]; then
          # Require settings in a file of any other format
          problem="needs its contentFile to hold settings"
        fi
        ;;
      *) problem="needs its contentFile inside the feature folder" ;;
    esac
    # Add the problem this file has to the feature's list
    if [ -n "$problem" ]; then
      found+="${found:+$'\n'}$feature: files[$i] $problem"
    fi
  done < <(jq -r '
    .customizations.o3s.files // [] | if type == "array" then to_entries[] else empty end
    | select(.value | type == "object" and (.contentFile | type == "string" and . != ""))
    | "\(.key)\t\(.value.contentFile)"' "$path")
  # Report the problems this feature has
  if [ -n "$found" ]; then
    echo "$found" >&2
    problems=$((problems + $(wc -l <<<"$found")))
  fi
done

echo "$checked features checked"
[ "$problems" -eq 0 ]
