# FaceSign Alpine Offline Installer (AMD64)

This is a single offline installation bundle for FaceSign on **Alpine Linux 3.22, 3.23, 3.24 and 3.25, x86_64**.

It contains:
- FaceSign APK
- sgerrand glibc compatibility APK and its public signing key
- Alpine runtime dependencies, including their recursive dependencies
- FFmpeg for RTSP/network camera decoding
- OpenRC for service registration
- Separate Alpine dependency APK sets for each supported release, including recursive dependencies
- Offline installation script and SHA-256 integrity manifest

The installer uses only the packages inside this bundle. It disables APK network access and verifies every bundled file before installation.

## 1. Install

1. Download and extract the artifact ZIP named `facesign-alpine-offline-amd64`.
2. Copy the extracted folder to the Alpine server, for example by USB drive.
3. Open a root shell and enter the extracted folder:

```sh
su -
cd /path/to/facesign-alpine-offline
chmod +x install-offline.sh
./install-offline.sh
```

The installer detects whether the server is Alpine 3.22, 3.23, 3.24 or 3.25 and selects the matching local APK repository automatically. Internet access is not required.

Do not install `gcompat` alongside the bundled sgerrand glibc compatibility package. The installer stops if it detects `gcompat`, rather than removing a package that other software may need.

## 2. Start the service

The package registers FaceSign with OpenRC. After the separately licensed face models and device-bound Check Pass license have been provisioned, start and inspect the service:

```sh
rc-service facesign start
rc-service facesign status
rc-update show | grep facesign
```

The timezone defaults to `Asia/Shanghai`. To use another school timezone, add a line such as the following to `/etc/conf.d/facesign`:

```sh
export FACESIGN_TZ=Asia/Tokyo
```

The server and teacher devices should use the same school timezone.

## 3. Important: models and offline license are separate

This installation bundle contains the FaceSign program and operating-system runtime packages. It does **not** include:

- `scrfd_10g.onnx` and `arcface_w600k_r50.onnx` face-recognition weights, which must be supplied under their applicable license
- The device-bound Check Pass `.cplic` license, which must be issued for this server

Place the authorized model files and checksum manifest in:

`/opt/facesign/models/by/`

The installer opens the temporary FaceSign activation page when run interactively and no license is present. From a browser on the same trusted LAN, download the `.cpreq` file, have the Check Pass administrator issue the signed `.cplic`, and upload it on the page. You can reopen this page later with `facesign-activate` to renew a license. If the installer is run without a TTY, run `facesign-activate` manually after installation.

The unified `install-offline.sh` detects the current distribution and selects the matching offline installer. This artifact contains the complete offline dependency set for Alpine; Debian/RPM require their dependencies to be preinstalled or supplied in the matching local package folders.

## 4. Integrity check

The installer automatically verifies `SHA256SUMS` before changing the system. You can also check it manually:

```sh
sha256sum -c SHA256SUMS
```

## 5. Compatibility

- Alpine Linux 3.22 / 3.23 / 3.24 / 3.25
- AMD64 / x86_64
- An already-installed Alpine system with its base `apk` package manager
- No internet connection required during FaceSign package installation

This bundle is not an Alpine operating-system installer and does not include the base OS.
