#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# Read the options, which the CLI uppercases: VERSION
FEATURE=blender
VERSION="$(option VERSION latest)"

# Accept only options in the feature's format, before anything is installed
require_version '^(latest|v?[0-9]+(\.[0-9]+){0,2})$'
# Name the build's platform first, so the install stops early on a machine outside the vendor's
# builds, before any package installs
PLATFORM="$(arch_name x86_64=linux-x64)"
# Name the oldest release verified to run on the base image the feature is tested on
MIN_VERSION=5.3.0
# Resolve releases from the project's git tags, as its builds publish on its own download site,
# unpack the build, and install the libraries it loads at run time, with a software renderer for
# the engines that draw through OpenGL
PACKAGES+=(
  git
  libegl1
  libgl1
  libgl1-mesa-dri
  libice6
  libsm6
  libx11-6
  libxext6
  libxfixes3
  libxi6
  libxkbcommon0
  libxrender1
  libxxf86vm1
  xz-utils
)

# Resolve the request to a release, its build and the vendor's list of checksums.
resolve_version() {
  local base
  tag="$(release_tag github blender/blender "$VERSION" --bare --tags)"
  base="https://download.blender.org/release/Blender${tag%.*}"
  url="$base/blender-$tag-$PLATFORM.tar.xz"
  checksums="$base/blender-$tag.sha256"
}

# Place the build in its own tree, with its command on the PATH.
install_program() {
  unpack /opt/blender
  link_bin /opt/blender blender
}

feature_main
