#!/bin/sh
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
BUNDLE_DIR=${1:-$SCRIPT_DIR}

usage() {
  cat <<'EOF'
FaceSign offline installer (automatic Linux detection)

Usage:
  sudo ./install-offline.sh [BUNDLE_DIR]

The installer detects the current distribution:
  Alpine       uses the bundled Alpine 3.22/3.23/3.24/3.25 dependency repository
  Debian/Ubuntu installs local .deb files without downloading dependencies
  Fedora/Rocky/Alma installs local .rpm files with repositories disabled

For Debian/RPM, all required dependency packages must already be installed
or included in BUNDLE_DIR/debian/ or BUNDLE_DIR/rpm/.
EOF
}
if [ "${1:-}" = "-h" ] || [ "${1:-}" = "--help" ]; then
  usage
  exit 0
fi
if [ "$#" -gt 1 ]; then
  usage >&2
  exit 2
fi
if [ ! -d "$BUNDLE_DIR" ]; then
  echo "Bundle directory does not exist: $BUNDLE_DIR" >&2
  exit 1
fi
BUNDLE_DIR=$(CDPATH= cd -- "$BUNDLE_DIR" && pwd)
if [ "$(id -u)" -ne 0 ]; then
  echo "Run this installer as root (for example: sudo ./install-offline.sh)." >&2
  exit 1
fi
if [ ! -r /etc/os-release ]; then
  echo "Cannot identify Linux distribution: /etc/os-release is missing." >&2
  exit 1
fi
. /etc/os-release

# Normalize common derivatives using their declared OS family.
case "${ID:-}" in
  alpine|debian|ubuntu|linuxmint|pop|elementary|zorin|fedora|rocky|almalinux|rhel|centos|ol|amzn) ;;
  *)
    case " ${ID_LIKE:-} " in
      *debian*|*ubuntu*) ID=debian ;;
      *rhel*|*fedora*) ID=fedora ;;
    esac
    ;;
esac

activate_if_needed() {
  if [ -t 0 ] && [ "${FACESIGN_SKIP_ACTIVATION:-0}" != "1" ] && [ ! -s /var/lib/facesign/check-pass/facesign.cplic ]; then
    echo "Opening the temporary FaceSign activation page..."
    facesign-activate
  else
    echo "Next step: run facesign-activate to export this device request and import the signed .cplic license."
  fi
}

case "${ID:-}" in
  alpine)
    if [ ! -x "$SCRIPT_DIR/install-alpine-offline.sh" ]; then
      echo "This is not the complete Alpine offline bundle." >&2
      echo "Download the GitHub artifact facesign-alpine-offline-amd64, extract it, and run its install-offline.sh." >&2
      exit 1
    fi
    exec "$SCRIPT_DIR/install-alpine-offline.sh" "$BUNDLE_DIR"
    ;;
  debian|ubuntu|linuxmint|pop|elementary|zorin)
    if ! command -v apt-get >/dev/null 2>&1; then
      echo "apt-get is required for this Debian-family system." >&2
      exit 1
    fi
    set --
    for package in "$BUNDLE_DIR"/*.deb "$BUNDLE_DIR"/debian/*.deb; do
      [ -f "$package" ] || continue
      set -- "$@" "$package"
    done
    if [ "$#" -eq 0 ]; then
      echo "No local .deb packages found. This offline bundle does not contain a Debian package set." >&2
      exit 1
    fi
    found_facesign=0
    for package in "$@"; do
      case "$package" in *facesign_*_amd64.deb) found_facesign=1 ;; esac
    done
    if [ "$found_facesign" -ne 1 ]; then
      echo "The local .deb package set does not contain the FaceSign AMD64 package." >&2
      exit 1
    fi
    echo "Detected ${PRETTY_NAME:-$ID}; installing local DEB packages without network downloads..."
    apt-get --no-download install -y "$@"
    activate_if_needed
    ;;
  fedora|rocky|almalinux|rhel|centos|ol|amzn)
    if command -v dnf >/dev/null 2>&1; then
      package_manager=dnf
    elif command -v yum >/dev/null 2>&1; then
      package_manager=yum
    else
      echo "dnf or yum is required for this RPM-family system." >&2
      exit 1
    fi
    set --
    for package in "$BUNDLE_DIR"/*.rpm "$BUNDLE_DIR"/rpm/*.rpm; do
      [ -f "$package" ] || continue
      set -- "$@" "$package"
    done
    if [ "$#" -eq 0 ]; then
      echo "No local .rpm packages found. This offline bundle does not contain an RPM package set." >&2
      exit 1
    fi
    found_facesign=0
    for package in "$@"; do
      case "$package" in *facesign-*.x86_64.rpm) found_facesign=1 ;; esac
    done
    if [ "$found_facesign" -ne 1 ]; then
      echo "The local .rpm package set does not contain the FaceSign AMD64 package." >&2
      exit 1
    fi
    echo "Detected ${PRETTY_NAME:-$ID}; installing local RPM packages with repositories disabled..."
    if [ "$package_manager" = dnf ]; then
      dnf --disablerepo='*' install -y "$@"
    else
      yum --disablerepo='*' localinstall -y "$@"
    fi
    activate_if_needed
    ;;
  *)
    case " ${ID_LIKE:-} " in
      *debian*|*ubuntu*) echo "Detected Debian-compatible system ${PRETTY_NAME:-$ID}, but ID=${ID:-unknown} is not explicitly supported by this offline bundle." >&2 ;;
      *rhel*|*fedora*) echo "Detected RPM-compatible system ${PRETTY_NAME:-$ID}, but ID=${ID:-unknown} is not explicitly supported by this offline bundle." >&2 ;;
      *) echo "Unsupported Linux distribution: ID=${ID:-unknown}, ID_LIKE=${ID_LIKE:-unknown}." >&2 ;;
    esac
    exit 1
    ;;
esac
