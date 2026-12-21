#!/usr/bin/env bash
# The install sequence every feature shares, carried unchanged by each feature.
# A feature names itself, defines how its program is resolved and installed, then runs the sequence.

# Default the dev user the CLI provisions, for features that act as that user
_REMOTE_USER="${_REMOTE_USER:-root}"

# Locate the feature's own files, and the root the system paths hang from, which only the
# library's tests move
FEATURE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FEATURE_ROOT="${_FEATURE_TEST_ROOT:-}"
# Find the commands under a moved root first
if [ -n "$FEATURE_ROOT" ]; then PATH="$FEATURE_ROOT/usr/local/bin:$PATH"; fi

# Read the options features share, and the packages every feature needs
STATE_DIR="${STATEDIR:-}"
VERSION="${VERSION:-}"
PACKAGES=(ca-certificates curl)
# Name the scripts a feature ships beside its hook, which the library installs with it
HOOKS=()

# Read an option the user set, or its default.
option() {
  local value="${!1:-}"
  printf '%s' "${value:-$2}"
}

# Report progress and failures under the feature's name.
log() { echo "$FEATURE: $*"; }
die() { echo "$FEATURE: $*" >&2; exit 1; }

# Name the CPU architecture the way the release names it.
arch_name() {
  local machine pair
  machine="$(uname -m)"
  # Fold the names some systems report into the kernel's own
  case "$machine" in
    amd64) machine=x86_64 ;;
    arm64) machine=aarch64 ;;
  esac
  # Look up the machine among the given pairs
  for pair in "$@"; do
    # Take the release's name for this machine
    if [ "${pair%%=*}" = "$machine" ]; then
      printf '%s' "${pair#*=}"
      return 0
    fi
  done
  die "unsupported architecture '$machine'"
}

# Resolve the requested version to the exact release it names: the latest release, the newest of
# a release line (major or major.minor), or an exact version as given. The host's latest release
# bounds both lookups, so each resolve lands on a published release. A project that publishes its
# builds elsewhere passes --tags, and its newest plain tag stands for its latest release.
release_tag() {
  local host="$1" repo="$2" version="${3#v}" bare="" prefix="" from_tags="" pattern remote latest="" tags="" tag=""
  shift 3
  # Read the switches for the number alone, the text the project's tags start with, and tags alone
  while [ "$#" -gt 0 ]; do
    # Take each switch by its name
    case "$1" in
      # Print the bare version number
      --bare) bare=1 ;;
      # Read only the tags behind the given text
      --prefix) prefix="$2"; shift ;;
      # Resolve from the project's tags
      --tags) from_tags=1 ;;
      # Stop on any other switch
      *) die "unknown release_tag switch '$1'" ;;
    esac
    shift
  done
  pattern="^${prefix}v?[0-9]+\.[0-9]+\.[0-9]+$"
  # Name an exact version's tag directly
  if [ "$version" != latest ] && ! [[ "$version" =~ ^[0-9]+(\.[0-9]+)?$ ]]; then
    tag="${prefix}v$version"
  else
    # Look up the latest release or a line on the remote
    # Name GitHub by its address, as every other host is named
    if [ "$host" = github ]; then host=github.com; fi
    # Ask the host for its latest release, the bound of every lookup
    if [ -z "$from_tags" ]; then
      latest="$(latest_release "$host" "$repo")"
      # Name a latest release that is missing or belongs to tags of another form
      [ -n "$latest" ] || die "could not resolve the latest version"
      [[ "$latest" =~ $pattern ]] || die "the latest release '$latest' sits outside the ${prefix}x.y.z tags"
    fi
    # Read the tags for a line, and for a project that resolves from its tags
    if [ "$version" != latest ] || [ -n "$from_tags" ]; then
      # Reach the host's repo, or the tests' own copy when they name one
      if [ -n "${_FEATURE_TEST_GIT:-}" ]; then remote="$_FEATURE_TEST_GIT/$host/$repo"; else remote="https://$host/$repo"; fi
      command -v git >/dev/null || die "resolving a release line needs git among the packages"
      # Keep the plain release tags behind the prefix, leaving pre-releases and peeled entries aside
      tags="$(GIT_TERMINAL_PROMPT=0 git ls-remote --tags "$remote" 2>/dev/null \
        | sed 's#^.*refs/tags/##' | grep -E "$pattern" || true)"
      # Narrow the tags to the requested line, when one is named
      if [ "$version" != latest ]; then tags="$(grep -E "^${prefix}v?${version//./\\.}\." <<<"$tags" || true)"; fi
      # Take the newest tag up to the latest release, or the newest tag when the tags stand alone
      for tag in $(sort -rV <<<"$tags") ""; do
        # Stop at the first tag the latest release covers
        if [ -z "$latest" ] || [ "$(printf '%s\n%s\n' "$tag" "$latest" | sort -V | tail -n1)" = "$latest" ]; then break; fi
      done
      # Name what is missing, the latest release or a release in the line
      if [ -z "$tag" ] && [ "$version" = latest ]; then die "could not resolve the latest version"; fi
      [ -n "$tag" ] || die "no release in the $version line"
    else
      tag="$latest"
    fi
  fi
  # Print the number alone when asked
  if [ -n "$bare" ]; then
    tag="${tag#"$prefix"}"
    printf '%s' "${tag#v}"
  else
    # Print the tag as the release names it
    printf '%s' "$tag"
  fi
}

# Print the tag of the host's latest release, read from the page its latest-release link leads to.
# GitHub, GitLab and Gitea each point that link at the newest published stable release.
latest_release() {
  local host="$1" repo="$2" link target
  # Name each host's link to its latest release
  case "$host" in
    # Place GitLab's link under the project's dash path
    gitlab.com) link="https://$host/$repo/-/releases/permalink/latest" ;;
    # Share one path across GitHub and Gitea
    *) link="https://$host/$repo/releases/latest" ;;
  esac
  # Read the redirect from the tests' own copy when they name one, and from the host otherwise
  if [ -n "${_FEATURE_TEST_RELEASES:-}" ]; then
    target="$(cat "$_FEATURE_TEST_RELEASES/${link#https://}" 2>/dev/null || true)"
  else
    target="$(curl -fsS -o /dev/null -w '%{redirect_url}' "$link" 2>/dev/null || true)"
  fi
  printf '%s' "${target##*/}"
}

# Install the packages the feature needs at build and at run time.
apt_install() {
  export DEBIAN_FRONTEND=noninteractive
  apt-get update
  apt-get install -y --no-install-recommends "$@"
  rm -rf "$FEATURE_ROOT"/var/lib/apt/lists/*
}

# Unpack the release into the work dir.
untar() {
  [ -n "$asset" ] || die "nothing was downloaded to unpack"
  tar -xf "$tmp/$asset" -C "$tmp" --strip-components="$(tar_depth)" --no-same-owner
}

# Count the folders to step past: the archive's single top folder, or none when its files sit at
# the top, as a zip is read.
tar_depth() {
  local entries
  entries="$(tar -tf "$tmp/$asset")"
  # Step past one folder only when every entry sits inside the same one
  if [ "$(cut -d/ -f1 <<<"$entries" | sort -u | wc -l)" -eq 1 ] && grep -q / <<<"$entries"; then
    echo 1
  else
    # Keep the entries where they sit
    echo 0
  fi
}

# Unpack the release into its own tree, without the archive's single top folder or its owners.
unpack() {
  local dest="$FEATURE_ROOT$1" staging="$tmp/unpacked" entries
  shift
  [ -n "$asset" ] || die "nothing was downloaded to unpack"
  # Start from an empty tree, so it holds exactly what the archive holds
  rm -rf "${dest:?}"
  install -d "$dest"
  # Unpack by the archive's format
  case "$asset" in
    # Unzip into a staging folder, then move its contents into the tree
    *.zip)
      [ "$#" -eq 0 ] || die "archive options apply to tarballs"
      command -v unzip >/dev/null || die "unpacking a zip needs unzip among the packages"
      unzip -q "$tmp/$asset" -d "$staging"
      # List the top entries, hidden ones included
      entries="$(find "$staging" -mindepth 1 -maxdepth 1)"
      # Step into a single top folder, and keep any other layout as the archive has it
      if [ -n "$entries" ] && [ "$(printf '%s\n' "$entries" | wc -l)" -eq 1 ] && [ -d "$entries" ]; then
        staging="$entries"
      fi
      find "$staging" -mindepth 1 -maxdepth 1 -exec mv -t "$dest" {} +
      ;;
    # Unpack a tarball straight into the tree, with the archive options passed on
    *)
      tar -xf "$tmp/$asset" -C "$dest" --strip-components="$(tar_depth)" --no-same-owner "$@"
      ;;
  esac
}

# Link a tree's commands onto the PATH: the named ones, or every one it holds.
link_bin() {
  local tree="$1" dir="$FEATURE_ROOT$1" bin="$FEATURE_ROOT/usr/local/bin" path name
  shift
  install -d "$bin"
  # Link every command the tree holds when the list is empty
  if [ "$#" -eq 0 ]; then
    [ -n "$(find "$dir" -mindepth 1 -maxdepth 1 2>/dev/null)" ] || die "no commands in $tree"
    # Link each entry of the tree
    for path in "$dir"/*; do ln -sf "$path" "$bin/"; done
  else
    # Link the named commands alone
    for name in "$@"; do ln -sf "$dir/$name" "$bin/$name"; done
  fi
}

# Accept only a requested version in the feature's format, before it reaches any command: the
# feature's version, or the one given under its option's name.
require_version() {
  local value="${2-$VERSION}" name="${3:-version}"
  [[ "$value" =~ $1 ]] || die "unsupported $name '$value'"
}

# Keep a setting for the feature's hooks, exactly as given.
record() { write_file "/usr/local/etc/$FEATURE/$1" "${2-}"; }

# Run a command as the dev user, in a login shell.
as_user() { su - "$_REMOTE_USER" -c "$1"; }

# Write a file with exactly the given content, readable by everyone.
write_file() {
  local path="$FEATURE_ROOT$1"
  install -d "$(dirname "$path")"
  printf '%s' "${2-}" > "$path"
  chmod 0644 "$path"
}

# Install the program's commands, optionally under a chosen name.
install_bin() {
  local dir="$FEATURE_ROOT/usr/local/bin"
  install -d "$dir"
  # Install a single command under the chosen name
  if [ "${2:-}" = as ]; then
    install -m 0755 "$1" "$dir/$3"
  else
    # Install every given command under its own name
    install -m 0755 "$@" "$dir/"
  fi
}

# Claim the state dir first, so a rejected path stops the build before it changes anything.
claim_state_dir() {
  [ -n "$STATE_DIR" ] || return 0
  [ -f "$FEATURE_DIR/state-dir.sh" ] || die "a state dir needs state-dir.sh in the feature"
  "$FEATURE_DIR/state-dir.sh" "$FEATURE" "$STATE_DIR"
}

# Check the download against a digest, by the algorithm its length shows.
check_digest() {
  local sum
  # Pick the tool by the digest's length
  case "${#1}" in
    64) sum=sha256sum ;;
    128) sum=sha512sum ;;
    *) die "malformed checksum for $asset" ;;
  esac
  ( cd "$tmp" && printf '%s  %s\n' "$1" "$asset" | "$sum" -c - ) || die "checksum mismatch for $asset"
}

# Download the release and verify it the one way the feature declared.
download_release() {
  local declared=0 kind digest
  # Count the ways of verifying the feature declared
  for kind in "$checksums" "$checksum" "$unverified" "$delegated"; do
    # Count each way the feature fills in
    if [ -n "$kind" ]; then declared=$((declared + 1)); fi
  done
  [ "$declared" -eq 1 ] || die "declare one of checksums, checksum, unverified or delegated"
  # Leave the download to the vendor's installer, which fetches and checks the program itself
  if [ -n "$delegated" ]; then
    log "delegating the download: $delegated"
    return 0
  fi
  asset="${url##*/}"
  curl -fsSL "$url" -o "$tmp/$asset"
  # Check the download against the release's checksum list
  if [ -n "$checksums" ]; then
    curl -fsSL "$checksums" -o "$tmp/checksums.txt"
    # Take the digest from the asset's line, matched by its exact name in either notation
    digest="$(awk -v a="$asset" '{ n = $2; sub(/^\*/, "", n) } n == a { print $1; exit }' "$tmp/checksums.txt")"
    [ -n "$digest" ] || die "no checksum for $asset in the list"
    check_digest "$digest"
  elif [ -n "$checksum" ]; then
    # Check the download against its own checksum file
    curl -fsSL "$checksum" -o "$tmp/$asset.sum"
    # Take the digest the file leads with, whether or not it names the asset too
    check_digest "$(awk '{ print $1; exit }' "$tmp/$asset.sum")"
  else
    # Rely on HTTPS alone, as the feature declared
    log "trusting the download over HTTPS: $unverified"
  fi
}

# Write the login profile from the lines the feature prints, when it prints any.
write_profile() {
  local lines dir="$FEATURE_ROOT/etc/profile.d"
  declare -F profile >/dev/null || return 0
  lines="$(profile)"
  [ -n "$lines" ] || return 0
  install -d "$dir"
  printf '%s\n' "$lines" > "$dir/$FEATURE.sh"
  chmod 0644 "$dir/$FEATURE.sh"
}

# Install the hooks the feature ships, which run when the container is created.
install_hooks() {
  local dir="$FEATURE_ROOT/usr/local/libexec/$FEATURE"
  local hook
  [ -f "$FEATURE_DIR/init.sh" ] || return 0
  install -d "$dir"
  # Install the hook and the scripts it runs
  for hook in init.sh "${HOOKS[@]}"; do
    install -m 0755 "$FEATURE_DIR/$hook" "$dir/$hook"
  done
  # Ship the state-dir guard when the feature carries one
  if [ -f "$FEATURE_DIR/state-dir.sh" ]; then
    install -m 0755 "$FEATURE_DIR/state-dir.sh" "$dir/state-dir.sh"
  fi
  # Ship the shared hook when the feature carries one
  if [ -f "$FEATURE_DIR/hook.sh" ]; then
    install -m 0644 "$FEATURE_DIR/hook.sh" "$dir/hook.sh"
  fi
  # Record the state dir, for the hook to prepare at create
  record state-dir "$STATE_DIR"
}

# Stop on a release older than the oldest the feature installs, before anything is downloaded.
check_floor() {
  local version="${tag#v}"
  [ -n "${MIN_VERSION:-}" ] || return 0
  [ "$(printf '%s\n' "$MIN_VERSION" "$version" | sort -V | head -n1)" = "$MIN_VERSION" ] \
    || die "$version is older than $MIN_VERSION, the oldest release this feature installs"
}

# Run a part the feature may define, when it does.
optional() {
  # Run the part only when the feature defines it
  if declare -F "$1" >/dev/null; then "$1"; fi
}

# Run the feature through the shared sequence.
feature_main() {
  local part
  # Stop when the feature leaves out a part it must define
  for part in resolve_version install_program; do
    declare -F "$part" >/dev/null || die "missing $part"
  done
  claim_state_dir
  apt_install "${PACKAGES[@]}"
  tag="" url="" asset="" checksums="" checksum="" unverified="" delegated=""
  resolve_version
  check_floor
  # Name the requested version beside the release when the two differ
  if [ -n "$VERSION" ] && [ "$VERSION" != "$tag" ]; then
    log "installing $tag ($VERSION)"
  else
    # Name the release alone
    log "installing $tag"
  fi
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  download_release
  install_program
  write_profile
  optional settings
  install_hooks
  optional post_install
  # Confirm the tool runs from the PATH, the feature's own way when it has one
  if declare -F confirm >/dev/null; then confirm; else "$FEATURE" --version; fi
}

# Keep the shared steps the same for every feature
readonly -f option log die arch_name release_tag latest_release apt_install untar tar_depth unpack link_bin write_file record as_user \
  require_version \
  install_bin claim_state_dir check_digest \
  download_release check_floor write_profile install_hooks optional feature_main
