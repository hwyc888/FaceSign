#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

usage() {
  cat <<'EOF'
Usage: ./install-alpine.sh [PACKAGE_DIR]

Run as root. PACKAGE_DIR defaults to the directory containing this script.
The directory must contain:
  facesign_*_x86_64.apk
  glibc-2.35-r1.apk
  sgerrand.rsa.pub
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

PACKAGE_DIR=${1:-$SCRIPT_DIR}
if [ ! -d "$PACKAGE_DIR" ]; then
  echo "Package directory does not exist: $PACKAGE_DIR" >&2
  exit 1
fi
PACKAGE_DIR=$(CDPATH= cd -- "$PACKAGE_DIR" && pwd)

case "$(uname -m)" in
  x86_64|amd64) ;;
  *)
    echo "This FaceSign package is AMD64/x86_64 only; detected: $(uname -m)" >&2
    exit 1
    ;;
esac

set -- "$PACKAGE_DIR"/facesign_*_x86_64.apk
if [ "$#" -ne 1 ] || [ ! -f "$1" ]; then
  echo "Expected exactly one facesign_*_x86_64.apk in $PACKAGE_DIR; found $#." >&2
  exit 1
fi
FACE_PACKAGE=$1

GLIBC_APK=$PACKAGE_DIR/glibc-2.35-r1.apk
SGERRAND_KEY=$PACKAGE_DIR/sgerrand.rsa.pub
if [ ! -f "$GLIBC_APK" ] || [ ! -f "$SGERRAND_KEY" ]; then
  echo "Alpine install requires glibc-2.35-r1.apk and sgerrand.rsa.pub in $PACKAGE_DIR." >&2
  exit 1
fi

if [ "$(id -u)" -ne 0 ]; then
  if command -v sudo >/dev/null 2>&1; then
    exec sudo -- "$SCRIPT_DIR/install-alpine.sh" "$PACKAGE_DIR"
  fi
  echo "Run this installer as root. Alpine systems commonly use: su -"
  exit 1
fi

if ! command -v apk >/dev/null 2>&1; then
  echo "apk is required; this installer is for Alpine Linux only." >&2
  exit 1
fi

if apk info -e gcompat >/dev/null 2>&1; then
  echo "gcompat is installed. FaceSign uses sgerrand glibc, which conflicts with gcompat's loader path." >&2
  echo "Review other packages that depend on gcompat, then remove gcompat manually before retrying." >&2
  exit 1
fi

# Install Bash for FaceSign's runtime management scripts; this installer itself only needs /bin/sh.
apk add --no-cache bash ca-certificates curl ffmpeg libatomic libgcc libgomp libstdc++ tzdata

mkdir -p /etc/apk/keys
install -m 0644 "$SGERRAND_KEY" /etc/apk/keys/sgerrand.rsa.pub
# apk verifies the sgerrand glibc APK with the public key installed above.
apk add --no-cache "$GLIBC_APK"

# The FaceSign executable uses /lib64/ld-linux-x86-64.so.2 as its ELF interpreter.
mkdir -p /lib64
ln -sf /usr/glibc-compat/lib/ld-linux-x86-64.so.2 /lib64/ld-linux-x86-64.so.2

# The FaceSign APK is currently unsigned; --allow-untrusted is therefore required.
apk add --allow-untrusted "$FACE_PACKAGE"

test -x /lib64/ld-linux-x86-64.so.2
echo "FaceSign installed successfully on Alpine."
if [ -t 0 ] && [ "${FACESIGN_SKIP_ACTIVATION:-0}" != "1" ] && [ ! -s /var/lib/facesign/check-pass/facesign.cplic ]; then
  echo "Opening the temporary FaceSign activation page. Use a browser on this server's trusted LAN."
  facesign-activate
else
  echo "Next: run facesign-activate to export the device request and import the signed .cplic license."
fi
