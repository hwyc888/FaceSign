#!/bin/sh
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
SERVICE_DIR="$SCRIPT_DIR"
if [ ! -f "$SERVICE_DIR/facesign.openrc" ] && [ -f /opt/facesign/scripts/linux/facesign.openrc ]; then
  SERVICE_DIR=/opt/facesign/scripts/linux
fi

usage() {
  cat <<'EOF'
Install and enable FaceSign as a system startup service.

Usage:
  sudo /opt/facesign/scripts/linux/install-service.sh

Supported service managers:
  systemd  Debian, Ubuntu, Fedora, Rocky Linux, AlmaLinux
  OpenRC    Alpine Linux

The service is enabled at boot. It starts immediately only when the
machine ID, licensed SCRFD/ArcFace models, device identity and offline
license are already present.
EOF
}

if [ "${1:-}" = "-h" ] || [ "${1:-}" = "--help" ]; then
  usage
  exit 0
fi
if [ "$#" -ne 0 ]; then
  usage >&2
  exit 2
fi

if [ "$(id -u)" -ne 0 ]; then
  if command -v sudo >/dev/null 2>&1; then
    exec sudo -- "$0"
  fi
  echo "Run this installer as root." >&2
  exit 1
fi

for command_file in /usr/bin/facesign-start /usr/bin/facesign-stop /usr/bin/facesign-status; do
  if [ ! -x "$command_file" ]; then
    echo "FaceSign is not installed completely: $command_file is missing." >&2
    exit 1
  fi
done

check_runtime_ready() {
  ready=0
  for path in \
    /etc/machine-id \
    /opt/facesign/models/by/scrfd_10g.onnx \
    /opt/facesign/models/by/arcface_w600k_r50.onnx \
    /opt/facesign/models/by/SHA256SUMS \
    /var/lib/facesign/check-pass/device.identity \
    /var/lib/facesign/check-pass/facesign.cplic
  do
    if [ ! -s "$path" ]; then
      echo "FaceSign startup deferred; prerequisite is missing: $path"
      ready=1
    fi
  done
  return "$ready"
}

enable_openrc() {
  if [ ! -x /sbin/openrc-run ] || ! command -v rc-update >/dev/null 2>&1; then
    return 1
  fi
  if [ ! -f "$SERVICE_DIR/facesign.openrc" ]; then
    echo "Missing OpenRC service definition: $SCRIPT_DIR/facesign.openrc" >&2
    return 1
  fi
  install -m 0755 "$SERVICE_DIR/facesign.openrc" /etc/init.d/facesign
  rc-update add facesign default
  echo "FaceSign is enabled for the OpenRC default runlevel."
  if check_runtime_ready; then
    if command -v rc-service >/dev/null 2>&1; then
      rc-service facesign start
    else
      echo "Run 'rc-service facesign start' after the OpenRC service tools are available."
    fi
  else
    echo "After installing the licensed models and importing the offline license, run: rc-service facesign start"
  fi
}

enable_systemd() {
  if ! command -v systemctl >/dev/null 2>&1; then
    return 1
  fi
  if [ ! -f "$SERVICE_DIR/facesign.service" ]; then
    echo "Missing systemd service definition: $SCRIPT_DIR/facesign.service" >&2
    return 1
  fi
  install -m 0644 "$SERVICE_DIR/facesign.service" /etc/systemd/system/facesign.service
  if [ -d /run/systemd/system ]; then
    systemctl daemon-reload
    systemctl enable facesign.service
    echo "FaceSign is enabled for the systemd multi-user target."
    if check_runtime_ready; then
      systemctl start facesign.service
    else
      echo "After installing the licensed models and importing the offline license, run: systemctl start facesign"
    fi
  else
    systemctl --root=/ enable facesign.service
    echo "FaceSign is enabled on disk for the next systemd boot."
    echo "After boot, install the licensed models and import the offline license, then run: systemctl start facesign"
  fi
}

if [ -f /etc/alpine-release ] && command -v rc-update >/dev/null 2>&1 && [ -x /sbin/openrc-run ]; then
  enable_openrc
elif [ -d /run/systemd/system ]; then
  enable_systemd
elif command -v rc-update >/dev/null 2>&1 && [ -x /sbin/openrc-run ]; then
  enable_openrc
elif command -v systemctl >/dev/null 2>&1; then
  enable_systemd
else
  echo "No supported init system detected. Install systemd or OpenRC, then rerun this script." >&2
  exit 1
fi
