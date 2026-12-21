#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# lean, lake and elan are on the PATH of a login shell, and lean reports its version.
for cmd in lean lake elan; do
  check "$cmd on PATH" bash -lc "command -v $cmd"
done
check "lean version" bash -lc "lean --version"

# The toolchain lives in its own tree, its commands linked onto the PATH.
check "lake links into the lean tree" bash -c 'case "$(readlink -f "$(command -v lake)")" in /opt/lean/*) ;; *) exit 1;; esac'
check "the container names the toolchains' home" bash -c '[ "$ELAN_HOME" = /opt/lean ]'
check "a process without the profile runs lake" bash --noprofile --norc -c 'lake --version'
check "the home holds none of the toolchain" bash -c '[ ! -e "$HOME/.elan" ]'

# The toolchain sits where elan keeps the release it names, so elan runs it without a download.
check "elan holds the toolchain as installed" bash -lc 'elan toolchain list | grep -q "^leanprover/lean4:v"'
check "the toolchain sits in elan's own place" bash -c 'ls -d /opt/lean/toolchains/leanprover--lean4---v* >/dev/null'

# A package using the core library alone builds and runs without the network.
project="$(mktemp -d)"
check "a new package builds and runs" bash -lc "cd '$project' && lake new hello && cd hello && lake build && .lake/build/bin/hello | grep -qx 'Hello, world!'"

# The feature keeps the build caches at their defaults when no state dir is set.
check "lake's cache left at its default" bash -lc '[ -z "${LAKE_CACHE_DIR:-}" ]'
check "mathlib's cache left at its default" bash -lc '[ -z "${MATHLIB_CACHE_DIR:-}" ]'

# Report the results
reportResults
