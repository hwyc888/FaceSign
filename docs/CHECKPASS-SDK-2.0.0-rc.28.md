# Check Pass SDK 2.0.0-rc.28 — FaceSign 集成说明

上传开发包：`check-pass-sdk-2.0.0-rc.28.zip`

压缩包 SHA-256：
`4263987dabbefa38973b9e22e34dc7747ea4c86b79baa8e8f150ad400f069817`

已校验随包 `SHA256SUMS.txt` 中全部文件。Go SDK 位于上传压缩包 `sdk/pkg/client` 与 `sdk/pkg/protocol`，支持两种**不能混用**的授权方式：

- **离线签名文件**：本项目使用 `internal/checkpasssdk/` 内的兼容离线验签实现，调用 `offlineauth.Open(...)`、`OfflineGuard.Check()`。产品命名空间固定为 `facesign`，可信 Ed25519 公钥已随应用固定，不包含任何服务器私钥。管理员签发的 `.cplic` 保存在本机 `data/check-pass`，每次访问业务 HTTP 入口与设置 API 前都需要验签；运行时定期检查，过期停用。
- **在线卡密**：上传 SDK 提供 `client.NewHosted`、`Activate`、`Heartbeat`、`Allowed` 与 `Release`。在线租约至多 60 秒，卡密续期只通过服务器签名回执生效。此分支**未实现在线卡密模式**，不得把离线 `.cplic` 当作可自动联网续租的卡密。

## 部署行为

未有有效本地签名文件时，FaceSign 在初始化人脸引擎或开启业务 Web 端口前，先在本机浏览器打开授权页。用户下载 `.cpreq`，由 Check Pass 管理员在后台签发并返回 `.cplic`，再在授权页导入。服务器不直接为离线签名文件提供自动续期查询接口。文件到期需要新的管理员签名文件；不得通过修改本机时间、信任未固定的公钥或猜测网站 API 来延长授权。

设备身份与 `.cplic` 应始终随数据库升级保留；勿打包或上传真实设备身份、真实卡密、客户数据库或服务器签名私钥。授权方案不能完全阻止具有本机管理员权限的人修改程序，离线设备也无法及时接收后台撤销。

## SDK 原始文档

上传包内请参阅 `docs/CLIENT-INTEGRATION.md`、`docs/OFFLINE-LICENSING.md`、`docs/SECURITY.md` 和 `docs/AI-CLIENT-PROMPT.md`。

说明：本仓库以已有 `internal/checkpasssdk` 源码作为集成依赖。开发包 ZIP 中的 Windows/Linux bridge 及 Python、Java、Node.js 示例不参与 Go 程序编译，未复制到发布包；本仓库不含原始 6MB ZIP 二进制归档。
