#!/usr/bin/env bash
set -e

# Read the user who runs the daemon, as recorded at build.
RUSER="$(cat /usr/local/etc/docker-in-docker/rootless-user 2>/dev/null || true)"

# Start the daemon only for a known non-root user.
if [ "$RUSER" = "root" ] || ! RUSER_ENT="$(getent passwd "$RUSER")"; then
  echo "docker-in-docker: needs a non-root remoteUser, the daemon stays down" >&2
  # Hand off to the container command.
  exec "$@"
  exit 0
fi

# Derive the user's id, home and runtime directory.
RUID="$(echo "$RUSER_ENT" | cut -d: -f3)"
RHOME="$(echo "$RUSER_ENT" | cut -d: -f6)"
RUNTIME_DIR="/run/user/${RUID}"
# Keep the store at a fixed path, so a volume can hold it for any account.
DATA_ROOT=/var/lib/docker-rootless

# Match the firewall backend to the host kernel.
if type iptables-legacy > /dev/null 2>&1 \
   && { grep -qE '^ip_tables\b' /proc/modules || [ -d /sys/module/ip_tables ]; } \
   && update-alternatives --list iptables 2>/dev/null | grep -q '/usr/sbin/iptables-legacy'; then
  # Use the legacy backend when the kernel runs it.
  update-alternatives --set iptables  /usr/sbin/iptables-legacy  || true
  update-alternatives --set ip6tables /usr/sbin/ip6tables-legacy || true
elif type iptables-nft > /dev/null 2>&1 \
     && update-alternatives --list iptables 2>/dev/null | grep -q '/usr/sbin/iptables-nft'; then
  # Use the newer backend everywhere else.
  update-alternatives --set iptables  /usr/sbin/iptables-nft  || true
  update-alternatives --set ip6tables /usr/sbin/ip6tables-nft || true
fi

export container=docker

# Give the daemon the mounts it expects.
if [ -d /sys/kernel/security ] && ! mountpoint -q /sys/kernel/security; then
  mount -t securityfs none /sys/kernel/security || true
fi
mountpoint -q /tmp || mount -t tmpfs none /tmp || true

# Nest the resource controllers wherever the host delegates them.
if [ -f /sys/fs/cgroup/cgroup.controllers ] && mkdir -p /sys/fs/cgroup/init 2>/dev/null; then
  # Move the running processes into a leaf, retrying while they settle.
  cg_tries=0
  until xargs -rn1 < /sys/fs/cgroup/cgroup.procs > /sys/fs/cgroup/init/cgroup.procs 2>/dev/null \
        || [ "$cg_tries" -ge 5 ]; do
    sleep 1
    cg_tries=$((cg_tries + 1))
  done
  # Hand the controllers down to that leaf.
  sed -e 's/ / +/g' -e 's/^/+/' < /sys/fs/cgroup/cgroup.controllers \
    > /sys/fs/cgroup/cgroup.subtree_control 2>/dev/null || true
fi

# Provide the network device the userspace network stack builds on.
if [ ! -c /dev/net/tun ]; then
  mkdir -p /dev/net
  mknod /dev/net/tun c 10 200 2>/dev/null || true
  # Open it to the user who runs the network stack.
  chmod 0666 /dev/net/tun 2>/dev/null || true
fi
# Name a missing network device here, where the cause is clear.
[ -c /dev/net/tun ] \
  || echo "docker-in-docker: no /dev/net/tun, the daemon comes up without networking" >&2

# Create the runtime and store directories for the daemon's user.
mkdir -p "$RUNTIME_DIR" "$DATA_ROOT"
# Keep the runtime directory, which holds the socket, private to that user.
chmod 0700 "$RUNTIME_DIR"
chown "$RUSER":"$RUSER" "$RUNTIME_DIR" "$DATA_ROOT" || true

# Read the daemon's settings from the state dir the build recorded, or from the daemon's own
# default place for its user.
STATE_DIR="$(cat /usr/local/etc/docker-in-docker/state-dir 2>/dev/null || true)"
if [ -n "$STATE_DIR" ]; then
  CONFIG="${STATE_DIR}/daemon.json"
else
  CONFIG="${RHOME}/.config/docker/daemon.json"
fi

# Give the id-mapping helpers the capabilities they run with.
for b in /usr/bin/newuidmap /usr/bin/newgidmap; do
  chmod u-s "$b" 2>/dev/null || true
  setcap cap_setuid,cap_setgid+ep "$b" 2>/dev/null || true
done

# Publish the socket under a fixed name for every account.
ln -sfn "${RUNTIME_DIR}/docker.sock" /run/docker-rootless.sock

start_dockerd() {
  local flags=()
  # Clear pid files from an earlier run, so the daemon starts fresh.
  find /run /var/run -iname 'docker*.pid' -delete 2>/dev/null || true
  find /run /var/run -iname 'container*.pid' -delete 2>/dev/null || true
  # Point the daemon at its settings in the state dir once they are there.
  if [ -n "$STATE_DIR" ] && [ -f "$CONFIG" ]; then flags+=(--config-file "$CONFIG"); fi

  # Run the daemon as its user in the dev container's network namespace, so its pulls and builds reach what the dev
  # container reaches, a proxy on its loopback included, with userspace networking for its containers and a private
  # pid namespace.
  runuser -u "$RUSER" -- env \
    HOME="$RHOME" \
    XDG_RUNTIME_DIR="$RUNTIME_DIR" \
    DOCKER_HOST="unix://${RUNTIME_DIR}/docker.sock" \
    PATH="/usr/bin:/usr/local/bin:/sbin:/usr/sbin:/bin" \
    DOCKERD_ROOTLESS_ROOTLESSKIT_NET=slirp4netns \
    DOCKERD_ROOTLESS_ROOTLESSKIT_DETACH_NETNS=true \
    DOCKERD_ROOTLESS_ROOTLESSKIT_FLAGS="--pidns" \
    dockerd-rootless.sh "${flags[@]}" --data-root "$DATA_ROOT" --storage-driver=overlay2 > /tmp/dockerd.log 2>&1
}

# Name the settings' current version, so the supervisor sees when they arrive or change.
config_stamp() { stat -c %Y "$CONFIG" 2>/dev/null || echo none; }

# Run the daemon and restart it whenever its settings change, retrying once after a failure and
# again once the settings change.
supervise() {
  local pid stamp failures=0
  # Start each daemon in its own process group, so a restart stops every process it spawned.
  set -m
  while :; do
    stamp="$(config_stamp)"
    if [ "$failures" -lt 2 ]; then
      start_dockerd &
      pid=$!
      while kill -0 "$pid" 2>/dev/null && [ "$(config_stamp)" = "$stamp" ]; do sleep 2; done
      if [ "$(config_stamp)" != "$stamp" ]; then
        echo "docker-in-docker: ${CONFIG} changed, restarting the daemon" >&2
        kill -TERM -- "-$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
        failures=0
        continue
      fi
      wait "$pid" 2>/dev/null || true
      failures=$((failures + 1))
      # Copy the daemon's log into the container log, where every run can read it.
      echo "docker-in-docker: rootless dockerd exited" >&2
      cat /tmp/dockerd.log >&2 || true
      sleep 2
    else
      # Wait for new settings before trying again.
      while [ "$(config_stamp)" = "$stamp" ]; do sleep 2; done
      failures=0
    fi
  done
}

# Supervise the daemon in the background, so the container command starts right away.
{
  # Trust any mounted CA, so the daemon reaches registries behind a TLS proxy.
  update-ca-certificates >/dev/null 2>&1 || true
  supervise
} &

# Hand off to the container command.
exec "$@"
