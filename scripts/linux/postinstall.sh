#!/bin/sh
set -eu

# Minimal Linux installations such as Alpine may not have a machine-id.
# Create one once so Check Pass can derive a stable installation fingerprint.
if [ ! -s /etc/machine-id ]; then
  machine_id="$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')"
  case "$machine_id" in
    *[!0-9a-f]*|'')
      echo "Unable to generate a valid Linux machine-id." >&2
      exit 1
      ;;
  esac
  if [ "${#machine_id}" -ne 32 ]; then
    echo "Generated Linux machine-id has an invalid length." >&2
    exit 1
  fi
  printf '%s\n' "$machine_id" > /etc/machine-id
  chmod 0444 /etc/machine-id
fi

# The FaceSign binary is linked with /lib64/ld-linux-x86-64.so.2.
# sgerrand's Alpine glibc package exposes the loader under /lib instead.
if [ -d /usr/glibc-compat/lib ] && [ -f /usr/glibc-compat/lib/ld-linux-x86-64.so.2 ]; then
  mkdir -p /lib64
  ln -sf /usr/glibc-compat/lib/ld-linux-x86-64.so.2 /lib64/ld-linux-x86-64.so.2
fi

# Register FaceSign for automatic startup when the host has systemd or OpenRC.
# Missing face models or an offline license defer the first start, not service enablement.
if [ -x /opt/facesign/scripts/linux/install-service.sh ]; then
  if ! /opt/facesign/scripts/linux/install-service.sh; then
    echo "WARNING: FaceSign service auto-registration was not completed; run /opt/facesign/scripts/linux/install-service.sh manually." >&2
  fi
fi

cat <<'EOF'
FaceSign Linux package installed.

Next steps:
  1. Run facesign-activate to open the temporary browser-based Check Pass activation page.
  2. Download the .cpreq device request, have the administrator issue .cplic, then upload it on that page.
  3. Place licensed SCRFD/ArcFace files in /opt/facesign/models/by/.
  4. Start FaceSign with systemctl start facesign (systemd) or rc-service facesign start (Alpine).

Data, TLS identity and offline authorization are stored under /var/lib/facesign.
EOF
