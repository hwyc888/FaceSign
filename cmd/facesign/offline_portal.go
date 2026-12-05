package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
	"github.com/hwyc888/FaceSign/internal/offlineauth"
)

const offlineLicensePage = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>FaceSign 设备授权</title>
<style>
*{box-sizing:border-box}body{background:#f3f6fb;font-family:system-ui,-apple-system,"Microsoft YaHei",sans-serif;color:#17243a;margin:0;padding:22px}
main{max-width:680px;margin:5vh auto;background:#fff;padding:30px;border-radius:16px;box-shadow:0 12px 40px #182e471c}
h1{font-size:25px;margin:0 0 12px}h2{font-size:17px;margin:22px 0 8px}
p,li{line-height:1.75;color:#526079}.step{padding:14px 16px;background:#f7f9fc;border-radius:10px;margin:12px 0}
a{color:#1d62df;font-weight:600}input{display:block;margin:12px 0;width:100%;padding:12px;border:1px solid #cbd5e1;border-radius:8px}
button{background:#1d62df;border:0;color:#fff;border-radius:8px;padding:13px 20px;font-size:16px;cursor:pointer}
small{display:block;margin-top:22px;color:#6b7280;line-height:1.7}
</style></head>
<body><main>
<h1>FaceSign 设备授权</h1>
<p>此页面用于为当前服务器申请和导入 Check Pass 离线授权。完成授权后，FaceSign 才能启动签到服务。</p>
<div class="step"><h2>第一步：导出本机硬件码</h2>
<p>本机硬件码：<code>{{DEVICE_HASH}}</code>。此硬件码与当前服务器绑定。</p>
<p>下载设备申请文件（.cpreq）。该文件包含本机设备指纹和设备公钥，请勿使用其他服务器的申请文件。</p>
<a href="{{BASE_PATH}}/device-request">下载 FaceSign 设备申请文件（.cpreq）</a></div>
<div class="step"><h2>第二步：在 Check Pass 管理端签发</h2>
<p>在 Check Pass 管理后台打开“离线授权”，上传刚才下载的 .cpreq，选择授权期限并生成 .cplic 授权证书。签名私钥只保留在管理端。</p></div>
<div class="step"><h2>第三步：导入授权证书</h2>
<form action="{{BASE_PATH}}/import" method="post" enctype="multipart/form-data">
<input type="hidden" name="token" value="{{TOKEN}}">
<label for="license">选择管理员签发的 .cplic 文件</label>
<input id="license" type="file" name="license" accept=".cplic" required>
<button type="submit">验证并导入证书</button>
</form></div>
<small>本页面只在授权期间临时开放。证书会在本机进行签名、设备绑定和有效期验证；验证失败不会覆盖已有有效证书。请仅在可信的局域网内访问此页面，完成导入后页面会自动关闭。</small>
</main></body></html>`

// awaitOfflineAuthorization keeps the desktop first-run flow on loopback.
func awaitOfflineAuthorization(cfg config, license *offlineauth.License, logger *slog.Logger) error {
	return serveOfflineAuthorization(cfg, license, logger, "127.0.0.1:0", true)
}

// serveOfflineAuthorizationPortal is used by the Linux facesign-activate command.
// It exposes only the temporary activation endpoints, never the attendance app.
func serveOfflineAuthorizationPortal(cfg config, license *offlineauth.License, logger *slog.Logger) error {
	return serveOfflineAuthorization(cfg, license, logger, cfg.OfflinePortalListen, false)
}

func serveOfflineAuthorization(cfg config, license *offlineauth.License, logger *slog.Logger, listenAddress string, openLocalBrowser bool) error {
	request, err := license.Request()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return fmt.Errorf("无法启动临时授权页面 %s: %w", listenAddress, err)
	}
	defer listener.Close()

	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(nonce)
	device, err := protocol.VerifyOfflineRequest(string(request))
	if err != nil {
		return fmt.Errorf("无法读取本机硬件码: %w", err)
	}
	basePath := "/activate/" + token
	accepted := make(chan struct{})
	handler := offlineAuthorizationHandler(cfg, license, request, device.DeviceHash, token, accepted)
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serveDone := make(chan error, 1)
	go func() { serveDone <- srv.Serve(listener) }()

	urls := offlinePortalURLs(listener.Addr(), basePath)
	for _, activationURL := range urls {
		logger.Info("请在浏览器打开 FaceSign 设备授权页面", "url", activationURL)
	}
	if openLocalBrowser && cfg.OpenBrowser && len(urls) > 0 {
		if err := openURL(urls[0]); err != nil {
			logger.Warn("无法自动打开本机浏览器，请手动访问授权页面", "url", urls[0], "error", err)
		}
	}

	select {
	case <-accepted:
		logger.Info("FaceSign 离线授权证书已导入")
	case serveErr := <-serveDone:
		if !errors.Is(serveErr, http.ErrServerClosed) {
			return fmt.Errorf("授权页面服务异常退出: %w", serveErr)
		}
		return errors.New("授权页面已关闭，证书尚未导入")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

func offlineAuthorizationHandler(cfg config, license *offlineauth.License, request []byte, deviceHash, token string, accepted chan struct{}) http.Handler {
	basePath := "/activate/" + token
	page := strings.ReplaceAll(offlineLicensePage, "{{TOKEN}}", token)
	page = strings.ReplaceAll(page, "{{BASE_PATH}}", basePath)
	page = strings.ReplaceAll(page, "{{DEVICE_HASH}}", deviceHash)
	var acceptedOnce sync.Once
	mux := http.NewServeMux()

	mux.HandleFunc(basePath, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != basePath || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, page)
		}
	})
	mux.HandleFunc(basePath+"/device-request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename=facesign.cpreq")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(request)
	})
	mux.HandleFunc(basePath+"/import", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !sameOriginActivationRequest(r) {
			http.Error(w, "Forbidden: activation page origin does not match this server; reopen the exact URL printed by facesign-activate", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if err := r.ParseMultipartForm(8192); err != nil || r.FormValue("token") != token {
			http.Error(w, "无效的授权请求，请刷新授权页面后重试。", http.StatusBadRequest)
			return
		}
		uploaded, header, err := r.FormFile("license")
		if err != nil {
			http.Error(w, "请选择管理员签发的 .cplic 授权文件。", http.StatusBadRequest)
			return
		}
		defer uploaded.Close()
		if strings.ToLower(filepath.Ext(header.Filename)) != ".cplic" {
			http.Error(w, "文件格式不正确，请选择 .cplic 授权证书。", http.StatusBadRequest)
			return
		}
		content, err := io.ReadAll(io.LimitReader(uploaded, 2049))
		if err != nil || len(content) == 0 || len(content) > 2048 {
			http.Error(w, "授权文件为空、过大或无法读取。", http.StatusBadRequest)
			return
		}
		checkPassDir := filepath.Join(filepath.Dir(cfg.DataPath), "check-pass")
		if err := os.MkdirAll(checkPassDir, 0700); err != nil {
			http.Error(w, "无法创建本机授权目录。", http.StatusInternalServerError)
			return
		}
		temp, err := os.CreateTemp(checkPassDir, ".import-*.cplic")
		if err != nil {
			http.Error(w, "无法暂存授权文件。", http.StatusInternalServerError)
			return
		}
		defer os.Remove(temp.Name())
		_, writeErr := temp.Write(content)
		if writeErr == nil {
			writeErr = temp.Sync()
		}
		if closeErr := temp.Close(); writeErr == nil {
			writeErr = closeErr
		}
		if writeErr != nil {
			http.Error(w, "无法保存授权文件。", http.StatusInternalServerError)
			return
		}
		expiry, err := license.Import(temp.Name())
		if err != nil {
			http.Error(w, "授权验证失败：证书签名、设备绑定或有效期不正确；原有有效证书不会被覆盖。", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = fmt.Fprintf(w, "<!doctype html><meta charset=utf-8><meta name=viewport content='width=device-width,initial-scale=1'><title>FaceSign 授权成功</title><h2>授权导入成功</h2><p>有效期至：%s</p><p>请返回服务器终端；如果模型已安装，FaceSign 将继续启动。</p>", expiry.Format(time.RFC3339))
		acceptedOnce.Do(func() { close(accepted) })
	})
	return mux
}

// sameOriginActivationRequest accepts the current HTTP/HTTPS origin and
// falls back to Referer only for browsers that omit the Origin header.
// The per-session random form token remains an additional CSRF protection.
func sameOriginActivationRequest(r *http.Request) bool {
	rawOrigin := r.Header.Get("Origin")
	if rawOrigin == "" {
		rawOrigin = r.Header.Get("Referer")
	} else {
		parsed, err := url.Parse(rawOrigin)
		if err != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return false
		}
	}
	parsed, err := url.Parse(rawOrigin)
	if err != nil || parsed.User != nil || parsed.Host == "" {
		return false
	}
	return sameActivationAuthority(parsed.Scheme, parsed.Host, r.Host)
}

func sameActivationAuthority(scheme, originHost, requestHost string) bool {
	scheme = strings.ToLower(scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	normalize := func(authority string) (string, bool) {
		parsed, err := url.Parse("//" + authority)
		if err != nil || parsed.User != nil || parsed.Hostname() == "" || parsed.Path != "" {
			return "", false
		}
		host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
		port := parsed.Port()
		if port == "" {
			if scheme == "https" {
				port = "443"
			} else {
				port = "80"
			}
		}
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return "", false
		}
		if ip := net.ParseIP(host); ip != nil {
			host = ip.String()
		}
		return net.JoinHostPort(host, strconv.Itoa(portNumber)), true
	}
	origin, ok := normalize(originHost)
	if !ok {
		return false
	}
	request, ok := normalize(requestHost)
	return ok && origin == request
}
func offlinePortalURLs(addr net.Addr, basePath string) []string {
	host, port, err := net.SplitHostPort(addr.String())
	if err != nil {
		return []string{"http://" + addr.String() + basePath}
	}
	hosts := make(map[string]struct{})
	ip := net.ParseIP(host)
	if host != "" && (ip == nil || !ip.IsUnspecified()) {
		hosts[host] = struct{}{}
	} else {
		hosts["127.0.0.1"] = struct{}{}
		hosts["::1"] = struct{}{}
		if addresses, err := net.InterfaceAddrs(); err == nil {
			for _, address := range addresses {
				interfaceIP, _, parseErr := net.ParseCIDR(address.String())
				if parseErr != nil || !interfaceIP.IsGlobalUnicast() || interfaceIP.IsLoopback() || interfaceIP.IsLinkLocalUnicast() {
					continue
				}
				hosts[interfaceIP.String()] = struct{}{}
			}
		}
	}
	ordered := make([]string, 0, len(hosts))
	for value := range hosts {
		ordered = append(ordered, value)
	}
	sort.Strings(ordered)
	urls := make([]string, 0, len(ordered))
	for _, value := range ordered {
		urls = append(urls, "http://"+net.JoinHostPort(value, port)+basePath)
	}
	return urls
}
