# FaceSign 离线授权部署

授权绑定 FaceSign（产品标识 `facesign`）、目标主机及其设备身份。导出和导入需要在**目标主机**上执行，且使用运行 FaceSign 的系统账号和同一 `--data` 路径。管理员可在有网络的设备上签发授权，再把文件传回目标机。

## Windows

在 FaceSign 目录打开 PowerShell。以下以便携版默认数据库路径为例。

```powershell
.\FaceSign.exe --data ".\data\facesign.db" --offline-request ".\facesign.cpreq"
```

在 Check Pass 后台的「离线授权」上传 `facesign.cpreq`，选择有效期并下载 `.cplic`。将文件传回目标机，再执行以下命令。

```powershell
.\FaceSign.exe --data ".\data\facesign.db" --offline-import ".\facesign.cplic"
.\FaceSign.exe --data ".\data\facesign.db" --offline-auth
```

使用 Windows 计划任务启动时，可在导入授权后以运行任务的同一 Windows 用户执行 `.\scripts\install.ps1 -OfflineAuth`。更新同一安装目录时，安装脚本保留已启用的离线验证参数。

## Ubuntu

在解压目录运行。已有部署如果覆盖了 `FACESIGN_DB_PATH`，下面的申请、导入和启动命令均使用该路径。

```bash
db="${FACESIGN_DB_PATH:-${FACESIGN_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/facesign}/facesign.db}"
./FaceSign --data "$db" --offline-request ./facesign.cpreq
```

在授权后台签发文件并传回目标机，再执行以下命令。

```bash
./FaceSign --data "$db" --offline-import ./facesign.cplic
FACESIGN_DB_PATH="$db" FACESIGN_OFFLINE_AUTH=true ./scripts/ubuntu/start.sh
```

## 续期与迁移

- 启用离线模式后，FaceSign 在初始化模型和数据库前验签。运行期间会为请求和后台检查复验文件。授权到期、文件缺失或验签失败时，服务会停止。续期可复用原申请，导入成功后若服务已停止，按原命令启动。
- 设备身份保存在数据库同级的 `check-pass/device.identity`，授权文件保存在 `check-pass/facesign.cplic`。更新同一设备时保留该目录。换设备或丢失设备身份需要重新向管理员申请。
- 默认使用随附 Check Pass SDK 的验签公钥。自建授权服务器可以通过可信配置设置 `FACESIGN_OFFLINE_PUBLIC_KEYS`，填写以逗号分隔的 Base64URL Ed25519 公钥。导入和服务使用同一组公钥，私钥由签发方保管。
- 纯离线授权以有效期为准。离线设备无法即时收到撤销，重启后也无法保证识别操作系统时钟回拨。
