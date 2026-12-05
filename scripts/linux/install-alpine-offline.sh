#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

usage() {
  cat <<'EOF'
Usage: ./install-alpine-offline.sh [BUNDLE_DIR]

Run as root on Alpine Linux x86_64.
Supports Alpine 3.22, 3.23, 3.24 and 3.25. No network access is required.
BUNDLE_DIR defaults to the directory containing this script.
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

BUNDLE_DIR=${1:-$SCRIPT_DIR}
if [ ! -d "$BUNDLE_DIR" ]; then
  echo "Bundle directory does not exist: $BUNDLE_DIR" >&2
  exit 1
fi
BUNDLE_DIR=$(CDPATH= cd -- "$BUNDLE_DIR" && pwd)

if [ "$(id -u)" -ne 0 ]; then
  echo "Run this installer as root. Alpine systems commonly use: su -" >&2
  exit 1
fi

if [ ! -f /etc/alpine-release ] || ! command -v apk >/dev/null 2>&1; then
  echo "This offline installer must run on an installed Alpine Linux system." >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64) ;;
  *)
    echo "This FaceSign package is AMD64/x86_64 only; detected: $(uname -m)" >&2
    exit 1
    ;;
esac

ALPINE_VERSION=$(cut -d. -f1,2 /etc/alpine-release)
case "$ALPINE_VERSION" in
  3.22|3.23|3.24|3.25) ;;
  *)
    echo "Unsupported Alpine version: $ALPINE_VERSION. This bundle supports 3.22, 3.23, 3.24 and 3.25." >&2
    exit 1
    ;;
esac

APK_DIR="$BUNDLE_DIR/alpine-$ALPINE_VERSION/x86_64/apks"
GLIBC_APK="$BUNDLE_DIR/glibc-2.35-r1.apk"
SGERRAND_KEY="$BUNDLE_DIR/sgerrand.rsa.pub"
if [ ! -d "$APK_DIR" ] || [ ! -s "$GLIBC_APK" ] || [ ! -s "$SGERRAND_KEY" ]; then
  echo "Offline bundle is incomplete for Alpine $ALPINE_VERSION." >&2
  exit 1
fi

set -- "$APK_DIR"/*.apk
if [ "$#" -eq 1 ] && [ ! -f "$1" ]; then
  echo "No Alpine dependency APK files were found for version $ALPINE_VERSION." >&2
  exit 1
fi

FACE_PACKAGE=""
for package in "$BUNDLE_DIR"/facesign_*_x86_64.apk; do
  [ -f "$package" ] || continue
  if [ -n "$FACE_PACKAGE" ]; then
    echo "Expected exactly one facesign_*_x86_64.apk in $BUNDLE_DIR." >&2
    exit 1
  fi
  FACE_PACKAGE=$package
done
if [ -z "$FACE_PACKAGE" ]; then
  echo "Expected one facesign_*_x86_64.apk in $BUNDLE_DIR." >&2
  exit 1
fi

if ! command -v sha256sum >/dev/null 2>&1 || [ ! -s "$BUNDLE_DIR/SHA256SUMS" ]; then
  echo "sha256sum or the bundle SHA256SUMS manifest is missing." >&2
  exit 1
fi
echo "Verifying offline bundle checksums..."
(cd "$BUNDLE_DIR" && sha256sum -c SHA256SUMS)

if apk info -e gcompat >/dev/null 2>&1; then
  echo "gcompat is installed. FaceSign uses sgerrand glibc, which conflicts with gcompat's loader path." >&2
  echo "Review other packages that depend on gcompat, then remove gcompat manually before retrying." >&2
  exit 1
fi

mkdir -p /etc/apk/keys
install -m 0644 "$SGERRAND_KEY" /etc/apk/keys/sgerrand.rsa.pub

echo "Installing bundled glibc and all Alpine runtime dependency APKs without network access..."
apk --repositories-file /dev/null --no-network add \
  --allow-untrusted --no-cache "$GLIBC_APK" "$@"

# The FaceSign executable uses /lib64/ld-linux-x86-64.so.2 as its ELF interpreter.
mkdir -p /lib64
ln -sf /usr/glibc-compat/lib/ld-linux-x86-64.so.2 /lib64/ld-linux-x86-64.so.2

echo "Installing FaceSign without network access..."
apk --repositories-file /dev/null --no-network add \
  --allow-untrusted --no-cache "$FACE_PACKAGE"

test -x /lib64/ld-linux-x86-64.so.2
test -x /usr/bin/facesign
test -x /usr/bin/facesign-activate
test -x /opt/facesign/scripts/linux/install-service.sh

# The package post-install hook normally registers OpenRC. Repeat the
# idempotent registration after OpenRC is installed to cover minimal systems.
if [ -x /opt/facesign/scripts/linux/install-service.sh ]; then
  /opt/facesign/scripts/linux/install-service.sh
fi

echo "FaceSign Alpine offline installation completed successfully."
echo "Alpine version: $ALPINE_VERSION"
echo "Timezone default: Asia/Shanghai (override with FACESIGN_TZ in /etc/conf.d/facesign)"
if [ -t 0 ] && [ "${FACESIGN_SKIP_ACTIVATION:-0}" != "1" ] && [ ! -s /var/lib/facesign/check-pass/facesign.cplic ]; then
  echo "Opening the temporary FaceSign activation page. Use a browser on this server's trusted LAN."
  facesign-activate
else
  echo "Next: run facesign-activate to export the device request and import the signed .cplic license."
fi
echo "Service: rc-service facesign start"
echo "Status:  rc-service facesign status"
