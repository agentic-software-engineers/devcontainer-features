#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

RUST="1.100.1"
RUSTUP="1.29.3"

# The feature installs the pinned releases of Rust and rustup.
check "rust pinned to $RUST" bash -lc "rustc --version | grep -qwF '$RUST'"
check "rustup pinned to $RUSTUP" bash -lc "rustup --version 2>/dev/null | grep -qwF '$RUSTUP'"

# Report the results
reportResults
