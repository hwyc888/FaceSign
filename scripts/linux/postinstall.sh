#!/bin/sh
set -eu
cat <<'EOF'
FaceSign Linux package installed.

Next steps:
  1. Place licensed SCRFD/ArcFace files in /opt/facesign/models/by/.
  2. Export a device request: sudo facesign --offline-request ./facesign.cpreq
  3. Import the administrator-signed license: sudo facesign --offline-import ./facesign.cplic
  4. Start FaceSign: sudo facesign-start
  5. Check or stop it: sudo facesign-status / sudo facesign-stop

Data, TLS identity and offline authorization are stored under /var/lib/facesign.
EOF
