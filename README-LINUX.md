# FaceSign Linux installation (AMD64)

This installer bundle contains native Linux packages and matching installation scripts.

| Distribution | Package | Tested target versions | Installer |
|---|---|---|---|
| Debian / Ubuntu | `.deb` | Debian 12/13, Ubuntu 22.04/24.04/26.04 | `install-deb.sh` |
| RHEL-compatible / Fedora | `.rpm` | Rocky Linux 9/10, AlmaLinux 10, Fedora 45 | `install-rpm.sh` |
| Alpine Linux | `.apk` | Alpine 3.22/3.23/3.24/3.25 | `install-alpine.sh` |

All packages in this build target **x86_64 / AMD64**. ARM64 packages are not included. Arch Linux and openSUSE do not have native packages in this bundle.

## 1. Download and extract

Download the GitHub Actions artifact named `facesign-linux-native-packages-amd64` from a successful **Build FaceSign Ubuntu** run. Extract the ZIP and keep all extracted files together.

The folder should contain:
- `install.sh` for automatic online installation and `install-offline.sh` for local-package installation
- the distribution-specific installer scripts
- one FaceSign package: `.deb`, `.rpm` or `.apk`
- for Alpine: `glibc-2.35-r1.apk` and `sgerrand.rsa.pub`
- `README-LINUX.md` and `SHA256SUMS`

Optionally verify the downloaded files before installation:

```bash
sha256sum -c SHA256SUMS
```

For offline installation, run `sudo ./install-offline.sh`. It detects the current Linux distribution and never downloads dependencies. The native package ZIP does not contain a complete dependency repository: Debian/RPM dependencies must be preinstalled or included under `debian/` or `rpm/`. For a fully offline Alpine installation, download the separate GitHub artifact `facesign-alpine-offline-amd64`; that artifact contains the recursive APK sets for Alpine 3.22/3.23/3.24/3.25.

## 2. One-command installation

On Debian, Ubuntu, Fedora, Rocky or AlmaLinux, open a terminal in the extracted folder and run:

```bash
chmod +x install.sh install-deb.sh install-rpm.sh install-alpine.sh
sudo ./install.sh
```

When run in an interactive terminal and no license is installed, the installer opens a temporary activation page and prints the LAN URL. Download the device request, have the Check Pass administrator sign it, then upload the returned `.cplic` file on that page. Use `sudo env FACESIGN_SKIP_ACTIVATION=1 ./install.sh` to skip this step.

`install.sh` reads `/etc/os-release` and automatically selects the correct package installer. You can pass another directory if the package files are stored elsewhere:

```bash
sudo ./install.sh /path/to/extracted/package-folder
```

On Alpine, switch to a root shell first (for example, `su -`), then run:

```sh
chmod +x install.sh install-alpine.sh
./install.sh
```

## 3. Run a distribution-specific installer

Use one of these scripts if you do not want automatic OS detection:

### Debian 12/13, Ubuntu 22.04/24.04/26.04

```bash
sudo ./install-deb.sh
```

The script installs APT dependencies and the local `.deb` package. APT resolves the required glibc, C++ runtime, OpenMP, Bash, curl and CA certificate dependencies. FFmpeg is recommended for RTSP/network-camera decoding.

### Fedora 45, Rocky Linux 9/10, AlmaLinux 10

```bash
sudo ./install-rpm.sh
```

The script uses DNF, or YUM where DNF is unavailable, to install the local `.rpm` and resolve its dependencies. FFmpeg availability depends on the enabled repositories; it is needed for RTSP/network-camera decoding.

### Alpine Linux 3.22/3.23/3.24/3.25

Run as root:

```sh
./install-alpine.sh
```

The installer entry point and Alpine-specific installer use Alpine's built-in `/bin/sh`, so Bash does not need to be preinstalled. The script:
1. Installs Alpine runtime dependencies, including the IANA `tzdata` database.
2. Adds the sgerrand public key and installs the signed glibc compatibility APK.
3. Creates the `/lib64/ld-linux-x86-64.so.2` loader link required by the FaceSign binary.
4. Installs the FaceSign APK.

#### Attendance timezone

Attendance day keys are calculated by the server, while the browser requests records using the teacher device's local date. Minimal Alpine systems commonly default to UTC; in the early morning in China this can store a check-in under the previous calendar day. The Alpine startup script therefore defaults the service to `Asia/Shanghai` unless the operator explicitly sets `FACESIGN_TZ`. The package installs `tzdata` so the IANA timezone is available.

If the school uses another timezone, add `export FACESIGN_TZ=Region/City` to `/etc/conf.d/facesign` before starting the OpenRC service, or pass it when starting manually, for example `FACESIGN_TZ=Asia/Tokyo facesign-start`. Teacher devices should use the same school timezone.

Do **not** install `gcompat` alongside sgerrand glibc. If `gcompat` is already installed, the script stops rather than removing it automatically, because other applications on the machine may depend on it.

The sgerrand glibc APK is a third-party compatibility package, not maintained by Alpine Linux. Alpine verifies its signature using the included upstream public key. The FaceSign APK generated by CI is currently unsigned, so the script uses `apk add --allow-untrusted` for that package. For production distribution, sign the FaceSign APK with your organization's trusted APK signing key and install the matching public key on target machines.

## 4. First-time setup and offline authorization

The package installs FaceSign under `/opt/facesign` and command wrappers under `/usr/bin`.

At any time, open the temporary hardware-request and certificate-import page with:

```bash
sudo facesign-activate
```

The command prints a temporary URL for the server's LAN addresses on port 8765. Open it from a browser on the same trusted network, download the `.cpreq` request, have the Check Pass administrator issue a signed `.cplic`, and upload it on the page. The portal closes after successful import. If the models are already installed, the command starts the registered service; otherwise it tells you to install the models and start the service afterwards. To renew an expired license, run `facesign-activate` again.

The temporary portal uses HTTP on the trusted LAN because it only transfers a signed device request and certificate. Do not expose port 8765 to the public Internet; the portal closes after successful import. The attendance application continues to use its separate HTTPS listener.

On minimal Linux installations where `/etc/machine-id` is missing or empty (including Alpine), the package post-install hook creates a persistent random 32-character machine ID once. Keep this file on the same host: do not delete it or copy it to another server. If an offline authorization request was created on a different host or before the machine ID was initialized, create a new request on this server and have it signed again.

The separately licensed SCRFD/ArcFace weights are not redistributed by this repository. Place the licensed files and checksum manifest here:

- `/opt/facesign/models/by/scrfd_10g.onnx`
- `/opt/facesign/models/by/arcface_w600k_r50.onnx`
- `/opt/facesign/models/by/SHA256SUMS`

The installer normally opens the browser activation page automatically. If you skipped activation or need to renew the license, run:

```bash
sudo facesign-activate
```

For advanced/manual deployments, the CLI still supports `facesign --offline-request FILE.cpreq` and `facesign --offline-import FILE.cplic`; both commands must use the same data directory and system identity as the service.

Stop the service with:

```bash
sudo facesign-stop
```

The package post-install hook automatically registers FaceSign for boot startup when systemd or OpenRC is available. It does not start the server until the required model files, device identity and valid offline license are present. You can rerun the service installer at any time:

```bash
sudo /opt/facesign/scripts/linux/install-service.sh
```

If you copied `install-service.sh` to `/opt/facesign` manually, it can also find the packaged service definitions under `/opt/facesign/scripts/linux`. Prefer running the packaged script from that directory.

### Service management

| Action | systemd (Debian/Ubuntu/RPM) | OpenRC (Alpine) |
|---|---|---|
| Start | `sudo systemctl start facesign` | `sudo rc-service facesign start` |
| Stop | `sudo systemctl stop facesign` | `sudo rc-service facesign stop` |
| Restart | `sudo systemctl restart facesign` | `sudo rc-service facesign restart` |
| Status | `sudo systemctl status facesign` | `sudo rc-service facesign status` |
| Enable at boot | `sudo systemctl enable facesign` | `sudo rc-update add facesign default` |

systemd logs: `sudo journalctl -u facesign -f`. Application logs: `/var/log/facesign/facesign.log`.

If models or the offline license are not installed yet, the service remains enabled but is not started. After provisioning them, run the appropriate Start command above. The service will then start automatically on subsequent boots.

Persistent data, TLS identity, device identity and offline license are kept under `/var/lib/facesign`. Logs and PID state are under `/var/log/facesign`. Package removal does not intentionally delete these paths; back them up before replacing the host or reinstalling.

## 5. Portable dependency helper

`scripts/linux/install-deps.sh` is a dependency-only helper for a manually extracted portable build. It does **not** install a FaceSign `.deb`, `.rpm` or `.apk` package. Use `install.sh` for the native package bundle described above.

## 6. Runtime and support notes

The native packages bundle FaceSign, the pinned ONNX Runtime CPU shared library, and glibc-compatible `libstdc++`/`libgcc_s` runtimes built against the Debian 11 baseline. Package-manager dependencies provide the remaining operating-system ABI libraries.

The Linux server supports browser cameras and network cameras. Direct USB-camera enumeration through the FaceSign host is Windows-only. FFmpeg is required for RTSP/network-camera video decoding.

The Linux build workflow runs Go tests and vet, loads the ONNX Runtime library, executes the Silent-Face model, and tests package installation on Debian/Ubuntu, RPM-based systems and Alpine.
