#!/usr/bin/env bash
set -euo pipefail

if [[ ${EUID:-$(id -u)} -ne 0 ]]; then
  if command -v sudo >/dev/null 2>&1; then
    exec sudo -- "$0" "$@"
  fi
  echo "Run this installer as root (sudo is not installed)." >&2
  exit 1
fi

if [[ ! -r /etc/os-release ]]; then
  echo "Cannot identify this Linux distribution: /etc/os-release is missing." >&2
  exit 1
fi
# shellcheck disable=SC1091
. /etc/os-release

install_debian() {
  apt-get update
  DEBIAN_FRONTEND=noninteractive apt-get install -y \
    bash ca-certificates curl ffmpeg libatomic1 libstdc++6 libgomp1
}

install_rpm() {
  local manager
  if command -v dnf >/dev/null 2>&1; then
    manager=dnf
  elif command -v yum >/dev/null 2>&1; then
    manager=yum
  else
    echo "Neither dnf nor yum is available." >&2
    exit 1
  fi
  "$manager" install -y bash ca-certificates curl-minimal glibc libatomic libstdc++ libgomp
  if ! "$manager" install -y ffmpeg-free; then
    echo "FFmpeg is not available from the enabled RPM repositories."
    echo "Install FFmpeg from your approved repository to enable RTSP camera decoding."
  fi
}

install_alpine() {
  apk add --no-cache bash ca-certificates curl ffmpeg libatomic libgcc libgomp libstdc++ tzdata
  local glibc_apk="/tmp/glibc-2.35-r1.apk"
  curl -fL --retry 3 --retry-all-errors \
    https://alpine-pkgs.sgerrand.com/sgerrand.rsa.pub \
    -o /etc/apk/keys/sgerrand.rsa.pub
  curl -fL --retry 3 --retry-all-errors \
    https://github.com/sgerrand/alpine-pkg-glibc/releases/download/2.35-r1/glibc-2.35-r1.apk \
    -o "$glibc_apk"
  apk add --no-cache "$glibc_apk"
  mkdir -p /lib64
  ln -sf /usr/glibc-compat/lib/ld-linux-x86-64.so.2 /lib64/ld-linux-x86-64.so.2
  rm -f "$glibc_apk"
}

install_arch() {
  pacman -Sy --needed --noconfirm bash ca-certificates curl ffmpeg gcc-libs libgomp
}

install_suse() {
  zypper --non-interactive install --no-recommends bash ca-certificates curl ffmpeg libgcc_s1 libgomp1 libstdc++6
}

case "${ID:-}" in
  ubuntu|debian|linuxmint|pop)
    install_debian
    ;;
  fedora)
    install_rpm
    ;;
  rhel|rocky|almalinux|centos|ol)
    install_rpm
    ;;
  alpine)
    install_alpine
    ;;
  arch)
    install_arch
    ;;
  opensuse*|sles)
    install_suse
    ;;
  *)
    case " ${ID_LIKE:-} " in
      *" debian "*) install_debian ;;
      *" rhel "*|*" fedora "*) install_rpm ;;
      *" alpine "*) install_alpine ;;
      *" arch "*) install_arch ;;
      *)
        echo "Unsupported Linux distribution: ID=${ID:-unknown}, ID_LIKE=${ID_LIKE:-unknown}" >&2
        exit 1
        ;;
    esac
    ;;
esac

echo "FaceSign runtime dependencies installed for ${PRETTY_NAME:-$ID}."
