#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
usage() {
  echo "Usage: sudo ./install-rpm.sh [PACKAGE_DIR]"
  echo "Install the FaceSign .rpm package from PACKAGE_DIR (defaults to this script's directory)."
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

shopt -s nullglob
packages=("$PACKAGE_DIR"/facesign-*.x86_64.rpm)
if [[ ${#packages[@]} -ne 1 ]]; then
  echo "Expected exactly one facesign-*.x86_64.rpm in $PACKAGE_DIR; found ${#packages[@]}." >&2
  exit 1
fi

if [[ ${EUID:-$(id -u)} -ne 0 ]]; then
  if command -v sudo >/dev/null 2>&1; then
    exec sudo -- "$SCRIPT_DIR/install-rpm.sh" "$PACKAGE_DIR"
  fi
  echo "Run this installer as root (sudo is not installed)." >&2
  exit 1
fi

if command -v dnf >/dev/null 2>&1; then
  dnf install -y "${packages[0]}"
elif command -v yum >/dev/null 2>&1; then
  yum localinstall -y "${packages[0]}"
else
  echo "Neither dnf nor yum is available; cannot install the RPM package." >&2
  exit 1
fi

echo "FaceSign installed successfully."
if [[ -t 0 && "${FACESIGN_SKIP_ACTIVATION:-0}" != "1" && ! -s /var/lib/facesign/check-pass/facesign.cplic ]]; then
  echo "Opening the temporary FaceSign activation page. Use a browser on this server's trusted LAN."
  facesign-activate
else
  echo "Next: run sudo facesign-activate to export the device request and import the signed .cplic license."
fi
