#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

usage() {
  cat <<'EOF'
FaceSign Linux installer

Usage:
  sudo ./install.sh [PACKAGE_DIR]

PACKAGE_DIR defaults to the directory containing this script. Keep the
FaceSign package, and on Alpine the sgerrand glibc APK and public key,
together in that directory.

Supported package families:
  Debian / Ubuntu       .deb
  Fedora / Rocky / Alma .rpm
  Alpine                .apk
EOF
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi
if [[ $# -gt 1 ]]; then
  usage >&2
  exit 2
fi

PACKAGE_DIR="${1:-$SCRIPT_DIR}"
if [[ ! -d "$PACKAGE_DIR" ]]; then
  echo "Package directory does not exist: $PACKAGE_DIR" >&2
  exit 1
fi
PACKAGE_DIR="$(cd -- "$PACKAGE_DIR" && pwd)"

case "$(uname -m)" in
  x86_64|amd64) ;;
  *)
    echo "This FaceSign package is AMD64/x86_64 only; detected: $(uname -m)" >&2
    exit 1
    ;;
esac

if [[ ! -r /etc/os-release ]]; then
  echo "Cannot identify this Linux distribution: /etc/os-release is missing." >&2
  exit 1
fi
# shellcheck disable=SC1091
. /etc/os-release

case "${ID:-}" in
  ubuntu|debian|linuxmint|pop|elementary|zorin)
    installer="install-deb.sh"
    ;;
  fedora|rocky|almalinux|rhel|centos|ol|amzn)
    installer="install-rpm.sh"
    ;;
  alpine)
    installer="install-alpine.sh"
    ;;
  *)
    case " ${ID_LIKE:-} " in
      *debian*)
        installer="install-deb.sh"
        ;;
      *rhel*|*fedora*)
        installer="install-rpm.sh"
        ;;
      *)
        echo "No native FaceSign package installer for ID=${ID:-unknown}, ID_LIKE=${ID_LIKE:-unknown}." >&2
        echo "Available packages: Debian/Ubuntu (.deb), Fedora/Rocky/Alma (.rpm), Alpine (.apk)." >&2
        echo "Arch and openSUSE are not included in this native package build." >&2
        exit 1
        ;;
    esac
    ;;
esac

if [[ ! -x "$SCRIPT_DIR/$installer" ]]; then
  echo "Installer script is missing or not executable: $SCRIPT_DIR/$installer" >&2
  exit 1
fi

echo "Detected ${PRETTY_NAME:-$ID}; using $installer"
exec "$SCRIPT_DIR/$installer" "$PACKAGE_DIR"
