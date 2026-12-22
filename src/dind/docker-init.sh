#!/usr/bin/env bash
set -e

# Read the dev user and the mode, as recorded at build
RUSER="$(cat /usr/local/etc/dind/user 2>/dev/null || true)"
MODE="$(cat /usr/local/etc/dind/mode 2>/dev/null || echo auto)"
# Keep the store and the socket at Docker's own paths, so the CLI finds the daemon in either mode
DATA_ROOT=/var/lib/docker
SOCKET=/run/docker.sock
LOG=/tmp/dockerd.log
# Keep NRI plugins where the daemon looks for them by default
NRI_PLUGINS=/usr/libexec/docker/nri-plugins

# Report whether the container runs with the privileges a rootful daemon needs: full administrative
# capability and a writable /sys.
privileged() {
  local caps
  caps="$(awk '/^CapEff:/ { print $2 }' /proc/self/status)"
  (( (0x$caps >> 21) & 1 )) && awk '$5 == "/sys" { print $6 }' /proc/self/mountinfo | grep -q '^rw'
}

# Report whether the default folder holds an NRI plugin the daemon can start.
nri_plugins() {
  find "$NRI_PLUGINS" -maxdepth 1 -type f -perm -u+x 2>/dev/null | grep -q .
}

# Report whether the engine runs NRI plugins, which it does from 29.2 on.
nri_engine() {
  local version major minor
  version="$(dockerd --version | sed -n 's/^Docker version \([0-9]*\)\.\([0-9]*\).*/\1 \2/p')"
  read -r major minor <<< "$version"
  [ -n "$major" ] && { [ "$major" -gt 29 ] || { [ "$major" -eq 29 ] && [ "$minor" -ge 2 ]; }; }
}

# Report whether a user namespace confines the container's root, so root inside maps to a plain
# user on the host.
confined() {
  [ "$(awk '$1 == 0 { print $2 }' /proc/self/uid_map)" != 0 ]
}

# Run rootful where the container runtime grants the privileges within a user namespace, and
# rootless otherwise, so a root that is root on the host takes an explicit rootful mode
if [ "$MODE" = auto ]; then
  # Pick rootful for a privileged root that a user namespace confines
  if privileged && confined; then MODE=rootful; else MODE=rootless; fi
fi
# Keep a rootful daemon down in a container short of the privileges, and say why
if [ "$MODE" = rootful ] && ! privileged; then
  echo "dind: rootful mode needs a privileged container runtime, the daemon stays down" | tee "$LOG" >&2
  # Hand off to the container command, where there is one
  exec "$@"
  exit 0
fi
# Start a rootless daemon only for a known non-root user
if [ "$MODE" = rootless ] && { [ "$RUSER" = "root" ] || ! RUSER_ENT="$(getent passwd "$RUSER")"; }; then
  echo "dind: rootless mode needs a non-root remoteUser, the daemon stays down" | tee "$LOG" >&2
  # Hand off to the container command, where there is one
  exec "$@"
  exit 0
fi

# Match the firewall backend to the host kernel
if type iptables-legacy > /dev/null 2>&1 \
   && { grep -qE '^ip_tables\b' /proc/modules || [ -d /sys/module/ip_tables ]; } \
   && update-alternatives --list iptables 2>/dev/null | grep -q '/usr/sbin/iptables-legacy'; then
  # Use the legacy backend when the kernel runs it
  update-alternatives --set iptables  /usr/sbin/iptables-legacy  || true
  update-alternatives --set ip6tables /usr/sbin/ip6tables-legacy || true
elif type iptables-nft > /dev/null 2>&1 \
     && update-alternatives --list iptables 2>/dev/null | grep -q '/usr/sbin/iptables-nft'; then
  # Use the newer backend everywhere else
  update-alternatives --set iptables  /usr/sbin/iptables-nft  || true
  update-alternatives --set ip6tables /usr/sbin/ip6tables-nft || true
fi

export container=docker

# Give the daemon the mounts it expects
if [ -d /sys/kernel/security ] && ! mountpoint -q /sys/kernel/security; then
  mount -t securityfs none /sys/kernel/security || true
fi
mountpoint -q /tmp || mount -t tmpfs none /tmp || true

# Nest the resource controllers wherever the host delegates them
if [ -f /sys/fs/cgroup/cgroup.controllers ] && mkdir -p /sys/fs/cgroup/init 2>/dev/null; then
  cg_tries=0
  # Move the running processes into a leaf, retrying while they settle
  until xargs -rn1 < /sys/fs/cgroup/cgroup.procs > /sys/fs/cgroup/init/cgroup.procs 2>/dev/null \
        || [ "$cg_tries" -ge 5 ]; do
    sleep 1
    cg_tries=$((cg_tries + 1))
  done
  # Hand the controllers down to that leaf
  sed -e 's/ / +/g' -e 's/^/+/' < /sys/fs/cgroup/cgroup.controllers \
    > /sys/fs/cgroup/cgroup.subtree_control 2>/dev/null || true
fi

# Provide the network device the userspace network stack builds on
if [ ! -c /dev/net/tun ]; then
  mkdir -p /dev/net
  mknod /dev/net/tun c 10 200 2>/dev/null || true
  # Open it to the user who runs the network stack
  chmod 0666 /dev/net/tun 2>/dev/null || true
fi
# Name a missing network device here, where the cause is clear
[ -c /dev/net/tun ] \
  || echo "dind: no /dev/net/tun, the daemon comes up without networking" >&2

# Read the daemon's settings from the state dir the build recorded, or from the daemon's own
# default place, with a rootful daemon reading the root-owned system config dir first
STATE_DIR="$(cat /usr/local/etc/dind/state-dir 2>/dev/null || true)"

# Prepare the paths of the daemon's user in rootless mode, and the system's in rootful mode
if [ "$MODE" = rootless ]; then
  # Derive the user's id, home and runtime directory
  RUID="$(echo "$RUSER_ENT" | cut -d: -f3)"
  RHOME="$(echo "$RUSER_ENT" | cut -d: -f6)"
  RUNTIME_DIR="/run/user/${RUID}"
  # Create the runtime and store directories for the daemon's user
  mkdir -p "$RUNTIME_DIR" "$DATA_ROOT"
  # Keep the runtime directory, which holds the socket, private to that user
  chmod 0700 "$RUNTIME_DIR"
  chown "$RUSER":"$RUSER" "$RUNTIME_DIR" "$DATA_ROOT" || true
  CONFIG="${STATE_DIR:-${RHOME}/.config/docker}/daemon.json"
  # Give the id-mapping helpers the capabilities they run with
  for b in /usr/bin/newuidmap /usr/bin/newgidmap; do
    chmod u-s "$b" 2>/dev/null || true
    setcap cap_setuid,cap_setgid+ep "$b" 2>/dev/null || true
  done
  # Lead the default socket to the user's daemon
  ln -sfn "${RUNTIME_DIR}/docker.sock" "$SOCKET"
else
  # Keep the store and the settings at the system's own paths
  mkdir -p "$DATA_ROOT"
  CONFIG=/etc/docker/daemon.json
  # Take the state dir's settings while the system config dir is empty.
  if [ ! -f "$CONFIG" ] && [ -n "$STATE_DIR" ]; then CONFIG="$STATE_DIR/daemon.json"; fi
fi

# Start the daemon in the chosen mode, with its settings when they are there.
start_dockerd() {
  local flags=()
  # Clear pid files from an earlier run, so the daemon starts fresh
  find /run /var/run -iname 'docker*.pid' -delete 2>/dev/null || true
  find /run /var/run -iname 'container*.pid' -delete 2>/dev/null || true
  # Point the daemon at its settings once they are there
  if [ -f "$CONFIG" ]; then flags+=(--config-file "$CONFIG"); fi

  # Start a rootful daemon here, and a rootless one below
  if [ "$MODE" = rootful ]; then
    # Run the NRI plugins the default folder holds, on an engine that runs them
    if nri_plugins; then
      # Enable the plugins on an engine that runs them
      if nri_engine; then
        flags+=(--nri-opts=enable=true)
      else
        # Start with the plugins off and name the release that runs them
        echo "dind: NRI plugins run on Engine 29.2 and later, the daemon starts without them" >&2
      fi
    fi
    # Run the daemon as root on the default socket, which the docker group reaches
    dockerd "${flags[@]}" --data-root "$DATA_ROOT" --group docker --storage-driver=overlay2 > "$LOG" 2>&1
    return
  fi
  # Run the daemon as its user in the dev container's network namespace, so its pulls and builds
  # reach what the dev container reaches, a proxy on its loopback included, with userspace
  # networking for its containers and a private pid namespace
  runuser -u "$RUSER" -- env \
    HOME="$RHOME" \
    XDG_RUNTIME_DIR="$RUNTIME_DIR" \
    DOCKER_HOST="unix://${RUNTIME_DIR}/docker.sock" \
    PATH="/usr/bin:/usr/local/bin:/sbin:/usr/sbin:/bin" \
    DOCKERD_ROOTLESS_ROOTLESSKIT_NET=slirp4netns \
    DOCKERD_ROOTLESS_ROOTLESSKIT_DETACH_NETNS=true \
    DOCKERD_ROOTLESS_ROOTLESSKIT_FLAGS="--pidns" \
    dockerd-rootless.sh "${flags[@]}" --data-root "$DATA_ROOT" --storage-driver=overlay2 > "$LOG" 2>&1
}

# Name the settings' current version, so the supervisor sees when they arrive or change.
config_stamp() { stat -c %Y "$CONFIG" 2>/dev/null || echo none; }

# Run the daemon and restart it whenever its settings change, retrying once after a failure and
# again once the settings change.
supervise() {
  local pid stamp failures=0
  # Start each daemon in its own process group, so a restart stops every process it spawned
  set -m
  # Keep a daemon running for as long as the container lives
  while :; do
    stamp="$(config_stamp)"
    # Start the daemon while fewer than two runs in a row have failed
    if [ "$failures" -lt 2 ]; then
      start_dockerd &
      pid=$!
      # Watch the daemon until it exits or its settings change
      while kill -0 "$pid" 2>/dev/null && [ "$(config_stamp)" = "$stamp" ]; do sleep 2; done
      # Restart the daemon on new settings
      if [ "$(config_stamp)" != "$stamp" ]; then
        echo "dind: ${CONFIG} changed, restarting the daemon" >&2
        kill -TERM -- "-$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
        failures=0
        continue
      fi
      wait "$pid" 2>/dev/null || true
      failures=$((failures + 1))
      # Copy the daemon's log into the container log, where every run can read it
      echo "dind: dockerd exited" >&2
      cat "$LOG" >&2 || true
      sleep 2
    else
      # Wait for new settings before trying again
      while [ "$(config_stamp)" = "$stamp" ]; do sleep 2; done
      failures=0
    fi
  done
}

# Supervise the daemon in the background, so the container command starts right away
{
  # Trust any mounted CA, so the daemon reaches registries behind a TLS proxy
  update-ca-certificates >/dev/null 2>&1 || true
  supervise
} &

# Hand off to the container command
exec "$@"
