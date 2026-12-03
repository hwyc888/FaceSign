# FaceSign 离线授权部署

**从此版本开始，每次运行必须持有有效 Check Pass 签名授权。** 原来的可选开关不再允许关闭授权；原有已安装设备升级前，请先从授权管理员获得与该设备匹配的 `.cplic`，否则系统会被锁定。

普通桌面启动时，如没有有效授权，程序首先打开仅监听 `127.0.0.1` 的设备授权页。可在页面下载设备申请文件，再导入管理员签发的授权文件。验证成功后，才继续启动 FaceSign 的人脸引擎和业务服务。开机后台任务不弹出授权页：必须先由交互用户完成导入。

**特别说明：** 离线授权文件有签名与到期时间，Check Pass 的离线接口没有“到期自动到网站读取续期”的操作；后台签发新文件并导入是必需的步骤。如需自动联网续期，应使用 SDK 独立的在线卡密 `Activate/Heartbeat` 协议。本版本仅强制离线认证，不能声称实现在线续租。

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

- 所有正常启动均要求有效离线授权，原 `--offline-auth` 标志仅为旧安装任务兼容保留，不再能关闭验证。FaceSign 在初始化模型和数据库前验签。运行期间会为请求和后台检查复验文件。授权到期、文件缺失或验签失败时，服务会停止。续期可复用原申请，导入成功后若服务已停止，按原命令启动。
- 设备身份保存在数据库同级的 `check-pass/device.identity`，授权文件保存在 `check-pass/facesign.cplic`。更新同一设备时保留该目录。换设备或丢失设备身份需要重新向管理员申请。
- 发布版固定信任随附 Check Pass SDK 的签名公钥。为避免使用者通过自定义环境变量替换验证根，正式启动将拒绝 `FACESIGN_OFFLINE_PUBLIC_KEYS` 覆盖；需要轮换或使用自建服务器时，请在受信软件更新中替换固定公钥并重新编译，签名私钥只由管理员保管。
- 纯离线授权以有效期为准。离线设备无法即时收到撤销，重启后也无法保证识别操作系统时钟回拨。
