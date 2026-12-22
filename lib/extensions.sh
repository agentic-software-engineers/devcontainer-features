#!/usr/bin/env bash
# Start a feature's VS Code extensions the way the editor starts them in a dev container: build the
# container with the feature, stream VS Code's server into it, install the extensions the feature
# names, open the feature's test workspace from a headless browser on the same network, and check
# the server's logs.
set -euo pipefail

feature="${1:?usage: extensions.sh <feature>}"
root="$(cd "$(dirname "$0")/.." && pwd)"
# Require each tool the check runs
for tool in devcontainer docker go jq curl; do
  command -v "$tool" >/dev/null || { echo "the extension check needs $tool" >&2; exit 1; }
done

# The VS Code release whose server the editor streams in
commit=5333c1dd678257d8b3d71cbd683e0923ad2d3d0d # 1.151.1
# The base image the feature tests run on, which the test workflow names
image="${IMAGE:?set IMAGE to the base image the test workflow names}"
user=ubuntu
port=8000
logs=/tmp/vscode-server-logs
# How long the client waits for every extension to activate, and how long it stays after that
activation_wait=180
settle=30

mapfile -t extensions < <(jq -r '.customizations.vscode.extensions[]?' "$root/src/$feature/devcontainer-feature.json")
# Pass a feature with an empty extension list straight away
if [ "${#extensions[@]}" -eq 0 ]; then
  echo "$feature names no VS Code extension"
  exit 0
fi

work="$(mktemp -d)"
net="extensions-$feature-$$"
# Remove the containers, the network and the scratch folders when the check ends
cleanup() {
  docker rm -f "$net-client" >/dev/null 2>&1 || true
  docker ps -aq --filter "label=extensions-check=$net" | xargs -r docker rm -f >/dev/null 2>&1 || true
  docker network rm "$net" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

# Lay out a dev container with the feature and the browser's image beside it
mkdir -p "$work/server/.devcontainer" "$work/client/.devcontainer"
cp -r "$root/src/$feature" "$work/server/.devcontainer/feature"
cp -r "$root/src/chrome-headless-shell" "$work/client/.devcontainer/feature"
# Open the feature's test workspace when it has one, so its extensions find the files they wait for
if [ -d "$root/test/$feature/workspace" ]; then
  cp -r "$root/test/$feature/workspace/." "$work/server/"
fi
# Build the server on the base image with git, as the workspace image carries it, so tools that sync
# over git take that path
cat > "$work/server/.devcontainer/Dockerfile" <<DOCKERFILE
FROM $image
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git \\
  && rm -rf /var/lib/apt/lists/*
DOCKERFILE
jq -n --arg user "$user" --arg net "$net" '{
  build: { dockerfile: "Dockerfile" }, remoteUser: $user, features: { "./feature": {} },
  runArgs: ["--network", $net, "--network-alias", "code"]
}' > "$work/server/.devcontainer/devcontainer.json"
jq -n --arg image "$image" '{ image: $image, features: { "./feature": {} } }' \
  > "$work/client/.devcontainer/devcontainer.json"

docker network create "$net" >/dev/null
devcontainer up --workspace-folder "$work/server" --id-label "extensions-check=$net" > "$work/up.json"
container="$(jq -r '.containerId' "$work/up.json")"
folder="$(jq -r '.remoteWorkspaceFolder' "$work/up.json")"
devcontainer build --workspace-folder "$work/client" --image-name "$net-client" > /dev/null

# Stream the server into the container the way the editor brings it in
case "$(uname -m)" in
  x86_64) arch=x64 ;;
  aarch64) arch=arm64 ;;
  *) echo "no VS Code server for $(uname -m)" >&2; exit 1 ;;
esac
server=".vscode-server/bin/$commit"
curl -fsSL "https://vscode.download.prss.microsoft.com/dbazure/download/stable/$commit/vscode-server-linux-$arch-web.tar.gz" \
  | docker exec -i -u "$user" "$container" sh -c "cd && mkdir -p $server && tar --no-same-owner -xz -C $server --strip-components=1"

# Install each extension the feature names, the way the editor installs a container's extensions
for id in "${extensions[@]}"; do
  devcontainer exec --workspace-folder "$work/server" --id-label "extensions-check=$net" \
    sh -c "~/$server/bin/code-server --accept-server-license-terms --install-extension $id"
done

# Sort the extensions by their manifests into those a client's start activates and those that
# start on a command: a start activates an extension that waits for the start itself, for a
# file in the workspace, or for a language
started=()
on_command=()
# Read each extension's manifest from the place the server installed it
for id in "${extensions[@]}"; do
  manifest="$(docker exec -u "$user" "$container" sh -c 'cat ~/.vscode-server/extensions/extensions.json' \
    | jq -r --arg id "$id" '.[] | select(.identifier.id | ascii_downcase == ($id | ascii_downcase)) | .relativeLocation')"
  # Count an extension whose manifest names a trigger of the start as one that must activate
  if docker exec -u "$user" "$container" sh -c "cat ~/.vscode-server/extensions/$manifest/package.json" \
    | jq -e '(.activationEvents // []) | any(. == "*" or . == "onStartupFinished"
      or startswith("workspaceContains:") or startswith("onLanguage:"))' > /dev/null; then
    started+=("$id")
  else
    # Count any other extension as one that starts on a command
    on_command+=("$id")
  fi
done

# Start the server in the user's environment, with its logs in one folder
devcontainer exec --workspace-folder "$work/server" --id-label "extensions-check=$net" sh -c \
  "nohup ~/$server/bin/code-server --accept-server-license-terms --host 0.0.0.0 --port $port \
  --without-connection-token --disable-telemetry --disable-workspace-trust --logsPath $logs \
  > /tmp/vscode-server.out 2>&1 < /dev/null &"
tries=0
# Wait for the line that says the server serves its web client
until docker exec "$container" grep -q 'Web UI available at' /tmp/vscode-server.out 2>/dev/null; do
  # Stop at a silent server, and print what it wrote
  if [ "$tries" -ge 60 ]; then
    docker exec "$container" cat /tmp/vscode-server.out >&2 || true
    exit 1
  fi
  tries=$((tries + 1))
  sleep 1
done

# Open the workspace and its main file from the browser, which treats the server's origin as secure
url="http://code:$port/?folder=$folder"
main="$(cd "$work/server" && find . -maxdepth 1 -type f -name 'main.*' | sort | head -n1)"
# Name the workspace's main file to the client, so extensions that wait for its language start
if [ -n "$main" ]; then
  url+="&payload=$(jq -rn --arg file "vscode-remote://code:$port$folder/${main#./}" '[["openFile", $file]] | tojson | @uri')"
fi
docker run -d --name "$net-client" --network "$net" "$net-client" chrome-headless-shell --no-sandbox --disable-gpu \
  --remote-debugging-port=9222 --unsafely-treat-insecure-origin-as-secure="http://code:$port" "$url" > /dev/null

# Count the extensions a start activates that the extension host has activated so far.
activated() {
  docker exec "$container" sh -c "cat $logs/exthost*/remoteexthost.log 2>/dev/null" \
    | sed -nE 's/.*ExtensionService#_doActivateExtension ([^,]+),.*/\1/p' | tr '[:upper:]' '[:lower:]' | sort -u \
    | grep -cxF -f <(printf '%s\n' "${started[@]}" | tr '[:upper:]' '[:lower:]') || true
}

waited=0
# Wait until every extension a start activates has activated, then a little longer for the errors
# that follow a start
until [ "${#started[@]}" -eq 0 ] || [ "$(activated)" -eq "${#started[@]}" ]; do
  # Stop waiting once the time is up, and let the check name each extension still waiting
  if [ "$waited" -ge "$activation_wait" ]; then break; fi
  waited=$((waited + 5))
  sleep 5
done
sleep "$settle"

docker cp "$container:$logs" "$work/logs"
accepted=()
# Hand the check the error lines the feature accepts, when it lists any
if [ -f "$root/test/$feature/extensions-accepted.json" ]; then
  accepted=(-accepted "$root/test/$feature/extensions-accepted.json")
fi
# Show the extension host's log and each extension's own logs when the check fails, for the
# reader of the run
if ! (cd "$root" && go run ./cmd/features extensions "${accepted[@]}" -on-command "$(IFS=,; echo "${on_command[*]}")" \
  "$work/logs" "${started[@]}"); then
  # Print each log under its path
  for file in "$work"/logs/exthost*/remoteexthost.log "$work"/logs/exthost*/*/*.log; do
    echo "--- ${file#"$work/logs/"}" >&2
    cat "$file" >&2
  done
  exit 1
fi
