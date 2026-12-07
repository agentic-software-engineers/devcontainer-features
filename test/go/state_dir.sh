#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# The build creates the state dir for the non-root dev user, whose home keeps it theirs
# across a UID remap.
check "state dir pre-created" test -d /home/ubuntu/.local/state/go
check "state dir writable by the dev user" bash -c 'touch /home/ubuntu/.local/state/go/.probe && rm /home/ubuntu/.local/state/go/.probe'
check "the folders above the state dir belong to the dev user" bash -c '[ "$(stat -c %U /home/ubuntu/.local /home/ubuntu/.local/state | sort -u)" = ubuntu ]'

# Run the hook as a container create does
/usr/local/libexec/go/init.sh

# The login profile keeps GOPATH, the build cache and the installed tools in the state dir.
check "GOPATH exported" bash -lc '[ "$(go env GOPATH)" = /home/ubuntu/.local/state/go ]'
check "GOCACHE exported" bash -lc '[ "$(go env GOCACHE)" = /home/ubuntu/.local/state/go/cache ]'
check "installed tools from the state dir on PATH" bash -lc 'case ":$PATH:" in *":/home/ubuntu/.local/state/go/bin:"*) ;; *) exit 1;; esac'

# A build fills the cache in the state dir.
project="$(mktemp -d)"
printf 'package main\n\nfunc main() {}\n' > "$project/main.go"
check "a build caches into the state dir" bash -lc "cd '$project' && go build -o /dev/null main.go && [ -n \"\$(ls -A /home/ubuntu/.local/state/go/cache)\" ]"

# The hook keeps the state dir private to the dev user.
check "state dir private to the dev user" \
  bash -c '[ -z "$(find /home/ubuntu/.local/state/go -maxdepth 0 -perm /g+rwx,o+rwx)" ]'

# The hook warns about a state dir on the container filesystem, where this scenario keeps it.
check "the hook reports the unmounted state dir" \
  bash -c '/usr/local/libexec/go/init.sh 2>&1 >/dev/null | grep -q "on the container filesystem"'

# The guard refuses a state dir outside the home and names the home in its refusal.
check "a state dir outside the home is refused" \
  bash -c '! /usr/local/libexec/go/state-dir.sh go /var/go'
check "the refusal names the home" \
  bash -c '/usr/local/libexec/go/state-dir.sh go /var/go 2>&1 | grep -q "must be inside /home/ubuntu"'

# Report the results
reportResults
