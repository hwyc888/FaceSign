# FaceSign 授权说明

## 在线卡密授权（默认模式）

从本版本开始，未启用 `--offline-auth` 时，FaceSign 默认要求在线 Check Pass 授权：

1. 首次打开 FaceSign 只显示软件认证页面。
2. 输入管理员提供的 Check Pass 认证码；勾选“在本机安全保存认证码”后才会记住卡密。
3. 激活成功后才会进入 FaceSign 登录页和业务功能。
4. SDK 使用设备 Ed25519 身份进行证明；设备身份文件位于数据库目录旁的 `check-pass/device.identity`。
5. Windows 使用当前 Windows 用户的 DPAPI 保护本地卡密；Linux 使用当前用户所有、权限为 0600 的 `check-pass/license.key` 文件。Linux 文件不是系统密钥环加密文件，应配合账户权限和磁盘加密使用。
6. SDK 按服务器签发的短租约发送心跳（服务器通常要求不超过 20 秒一次，单次租约最长 60 秒）。网络错误不会延长本地租约。
7. 卡密到期后，FaceSign 会使用内存中或本机记住的卡密重新联系授权网站。管理员续期后可自动重新激活；未续期、被禁用或授权服务不可用直到租约到期时，FaceSign 保持锁定。
8. 设置页面打开前会额外执行一次授权心跳复核；所有业务 API 和静态业务页面也受授权中间件保护。

在线授权服务地址由随包 Check Pass SDK 固定为 `https://118.178.133.127:8888`，服务器签名公钥固定在 Go SDK 中。不要将卡密、会话令牌或设备私钥写入日志、配置样例或版本库。

## 纯离线签名授权（显式选择）

没有网络的设备可继续使用已有的签名离线授权流程。离线模式不会自动回退到在线模式，必须由管理员明确启用。

- 在目标设备导出申请文件：`FaceSign.exe --offline-request facesign-device.cpreq`
- 管理员根据申请文件签发 `.cplic` 文件。
- 在目标设备导入签名授权：`FaceSign.exe --offline-import facesign-license.cplic`
- 以离线模式启动：`FaceSign.exe --offline-auth`

Linux 使用相同参数：`./FaceSign --offline-request facesign-device.cpreq`、`--offline-import facesign-license.cplic` 和 `--offline-auth`。

离线签名文件到期后必须重新签发并导入新的 `.cplic` 文件。纯离线模式无法自动联系授权网站，也不能即时接收服务器撤销。

## 运维注意事项

- 不要删除 `check-pass/device.identity` 来尝试重置授权；设备身份损坏或丢失需要管理员解绑并重新登记。
- 记住卡密仅保存认证码，不保存会话令牌；进程重启后必须重新向授权网站激活。
- 授权失效时，正在运行的摄像头/识别流会停止，浏览器会回到认证页面。
- 更换主机、重装操作系统或更换 Windows 用户账户可能改变设备指纹或无法解开 DPAPI 数据，应由授权管理员执行设备解绑/重新绑定。
