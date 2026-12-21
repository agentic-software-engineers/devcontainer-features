#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# Keep the tool's daily look for a newer release out of the checks
export BEND_NO_TELEMETRY=1

# bend is on the PATH of a login shell, and reports its version.
check "bend on PATH" bash -lc "command -v bend"
check "bend version" bash -lc "bend version"

# The release sits in a tree of its own, where the binary finds the library and the guide beside it.
check "bend installed in its own tree" bash -c 'case "$(readlink -f /usr/local/bin/bend)" in /opt/bend/bin/bend) ;; *) exit 1;; esac'
check "the library beside the binary" test -f /opt/bend/bend2/base.bend
check "the guide prints" bash -lc "bend guide | grep -q ."

# A program using Base alone checks and runs without the network.
project="$(mktemp -d)"
printf 'import Base\n\ndef main() -> IO(Unit):\n  do IO<Unit>:\n    IO.print("Hello, world!")\n' > "$project/hello.bend"
check "a program checks and runs" bash -lc "cd '$project' && bend hello.bend | grep -qx 'Hello, world!'"

# The tree belongs to root, so the tool stays at the release the build installed.
check "the tree belongs to root" bash -c '[ "$(stat -c %U /opt/bend)" = root ]'

# The tool's home keeps the vendor default when no state dir is set.
check "home left at the vendor default" bash -c '[ ! -L "$HOME/.bend" ]'

# Report the results
reportResults
