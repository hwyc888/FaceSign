# FaceSign Linux packages (AMD64)

This release provides native package-manager archives for the current Linux distribution families:

| Distribution family | Package | Tested target versions |
|---|---|---|
| Debian / Ubuntu | `.deb` | Debian 12/13, Ubuntu 22.04/24.04/26.04 |
| RHEL-compatible / Fedora | `.rpm` | Rocky Linux 9/10, AlmaLinux 10, Fedora 45 |
| Alpine Linux | `.apk` | Alpine 3.23/3.24 |

The current native packages target **x86_64 / AMD64**. ARM64 packages are not included in this build.

## Install

### Debian / Ubuntu

Install the downloaded `.deb` file. The package manager resolves the required glibc, C++ runtime, OpenMP, Bash, curl and CA certificate libraries.

```bash
sudo apt install ./facesign_*_amd64.deb
```

### Fedora / Rocky Linux / AlmaLinux

```bash
sudo dnf install ./facesign-*.x86_64.rpm
```

The RPM declares glibc, libatomic, libstdc++, libgomp, Bash, curl and CA certificate dependencies. FFmpeg is recommended separately where available; some RHEL-compatible repositories require an approved third-party FFmpeg repository.

### Alpine Linux

The Alpine package uses the same glibc-targeted FaceSign and official ONNX Runtime CPU libraries as the other Linux packages. Alpine uses musl libc, so the package declares **gcompat** as its glibc ABI compatibility layer, along with libatomic, libstdc++, libgcc and libgomp. This is a compatibility package, not a native musl build of ONNX Runtime.

For an unsigned CI test package:

```sh
sudo apk add --no-cache gcompat libstdc++ libgcc libgomp bash curl ca-certificates
sudo apk add --allow-untrusted ./facesign-*.apk
```

The CI-generated APK is unsigned. Do not distribute it as a trusted production package until it is signed with your organization's trusted APK signing key and the corresponding public key is installed on target machines.

## First-time setup and offline authorization

The package installs the application under `/opt/facesign` and command wrappers under `/usr/bin`.

The SCRFD/ArcFace weights are not redistributed by this repository. Install the separately licensed files and checksum manifest under:

- `/opt/facesign/models/by/scrfd_10g.onnx`
- `/opt/facesign/models/by/arcface_w600k_r50.onnx`
- `/opt/facesign/models/by/SHA256SUMS`

Then create and import the device-bound Check Pass offline license using the **same system account and data directory**:

```bash
sudo facesign --offline-request ./facesign.cpreq
# Submit facesign.cpreq to the Check Pass administrator and obtain facesign.cplic.
sudo facesign --offline-import ./facesign.cplic
sudo facesign-start
sudo facesign-status
```

Stop the service with `sudo facesign-stop`. The package does not create a systemd unit automatically.

Persistent data, TLS identity, device identity and offline license are kept under `/var/lib/facesign`; logs and PID state are under `/var/log/facesign`. Package removal does not intentionally delete these paths. Back them up before replacing the host or reinstalling.

## Runtime libraries

The native packages bundle FaceSign and the pinned ONNX Runtime CPU shared library. Package-manager dependencies provide the operating-system ABI libraries. FFmpeg is optional for the core application but required for RTSP/network-camera video decoding.

For a portable archive instead of a native package, use `scripts/linux/install-deps.sh` to install dependencies for supported package managers, then extract the archive and use the scripts under `scripts/ubuntu/`.

## Alpine compatibility note

Official ONNX Runtime Linux CPU binaries are glibc-targeted. Alpine's `gcompat` provides a glibc compatibility layer for musl-based systems. The Alpine artifact is published only if the CI container test successfully loads the packaged ONNX Runtime and executes the real Silent-Face model. If that test fails, the Alpine package must not be treated as supported; use a glibc distribution until a native musl ONNX Runtime build is available.

## Build validation

The Linux build workflow tests the native packages and the actual ONNX Runtime model on Debian, Ubuntu, RPM-based and Alpine containers. It also runs Go tests and vet before publishing the package artifacts.
