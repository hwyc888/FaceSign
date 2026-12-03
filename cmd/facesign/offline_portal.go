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
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hwyc888/FaceSign/internal/offlineauth"
)

const offlineLicensePage = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>FaceSign 设备授权</title>
<style>body{background:#f4f7fb;font-family:system-ui,sans-serif;color:#14233d;margin:0;padding:24px}
main{max-width:580px;margin:7vh auto;background:#fff;padding:30px;border-radius:16px;box-shadow:0 12px 40px #182e471c}
h1{font-size:26px}p{line-height:1.7;color:#526079}a{color:#1f65d5}
input{display:block;margin:15px 0;width:100%;box-sizing:border-box;padding:10px;border:1px solid #cbd5e1;border-radius:8px}
button{background:#1d62df;border:0;color:#fff;border-radius:8px;padding:12px 20px;font-size:16px;cursor:pointer}
small{display:block;margin-top:20px;color:#6b7280}</style></head>
<body><main><h1>FaceSign 需要授权</h1>
<p>请先下载此设备的认证申请文件，交给 Check Pass 管理员签发。拿到授权文件后在这里导入。验证通过后才会启动 FaceSign。</p>
<p><a href="/device-request">下载设备申请文件（.cpreq）</a></p>
<form action="/import" method="post" enctype="multipart/form-data">
<input type="hidden" name="token" value="{{TOKEN}}">
<label for="license">选择管理员签发的 .cplic 授权文件</label>
<input id="license" type="file" name="license" accept=".cplic" required>
<button type="submit">验证授权并启动</button></form>
<small>授权文件与设备绑定，安全保存在本机。到期后需由管理员续签，不会自动信任来自未知网站的文件。</small>
</main></body></html>`

// awaitOfflineAuthorization only serves a loopback activation page. No FaceSign
// database, face model or business HTTP listener is started before validation.
func awaitOfflineAuthorization(cfg config, license *offlineauth.License, logger *slog.Logger) error {
	request, err := license.Request()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("无法启动本机授权页面: %w", err)
	}
	defer listener.Close()
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(nonce)
	origin := "http://" + listener.Addr().String()
	page := strings.ReplaceAll(offlineLicensePage, "{{TOKEN}}", token)
	accepted := make(chan struct{})
	var acceptedOnce sync.Once
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("/device-request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename=facesign.cpreq")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(request)
	})
	mux.HandleFunc("/import", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Origin") != origin {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if err := r.ParseMultipartForm(8192); err != nil || r.FormValue("token") != token {
			http.Error(w, "无效的授权请求", http.StatusBadRequest)
			return
		}
		uploaded, _, err := r.FormFile("license")
		if err != nil {
			http.Error(w, "请选择授权文件", http.StatusBadRequest)
			return
		}
		defer uploaded.Close()
		temp, err := os.CreateTemp(filepath.Join(filepath.Dir(cfg.DataPath), "check-pass"), ".import-*.cplic")
		if err != nil {
			http.Error(w, "无法保存授权文件", http.StatusInternalServerError)
			return
		}
		defer os.Remove(temp.Name())
		_, err = io.Copy(temp, io.LimitReader(uploaded, 4096))
		err = errors.Join(err, temp.Close())
		if err != nil {
			http.Error(w, "无法读取授权文件", http.StatusBadRequest)
			return
		}
		if _, err := license.Import(temp.Name()); err != nil {
			http.Error(w, "授权未通过，请检查文件、设备绑定及有效期", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><meta charset=utf-8><h2>授权成功，FaceSign 正在启动。请关闭此窗口。</h2>")
		acceptedOnce.Do(func() { close(accepted) })
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	go func() { _ = srv.Serve(listener) }()
	logger.Info("FaceSign activation is required", "url", origin)
	if err := openURL(origin); err != nil {
		logger.Warn("无法自动打开授权页面，请在本机浏览器访问上述地址", "error", err)
	}
	<-accepted
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}
