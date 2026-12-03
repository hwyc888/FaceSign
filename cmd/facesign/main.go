package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/hwyc888/FaceSign/internal/face"
	"github.com/hwyc888/FaceSign/internal/liveness"
	"github.com/hwyc888/FaceSign/internal/licensing"
	"github.com/hwyc888/FaceSign/internal/models"
	"github.com/hwyc888/FaceSign/internal/offlineauth"
	"github.com/hwyc888/FaceSign/internal/person"
	"github.com/hwyc888/FaceSign/internal/store"
	webapp "github.com/hwyc888/FaceSign/internal/web"
)

var version = "dev"

func main() {
	hideConsoleIfRequested(os.Args[1:])
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(logger); err != nil {
		logger.Error("FaceSign stopped", "error", err)
		writeStartupError(err)
		showStartupFailure(err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	guard, commandOnly, err := prepareOfflineAuth(cfg, logger)
	if err != nil || commandOnly {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var onlineLicense *licensing.Manager
	if guard == nil {
		onlineLicense, err = licensing.Open(cfg.DataPath)
		if err != nil {
			return fmt.Errorf("准备 Check Pass 在线授权失败: %w", err)
		}
		if err := onlineLicense.Start(ctx); err != nil {
			onlineLicense.Close()
			return fmt.Errorf("启动 Check Pass 在线授权失败: %w", err)
		}
		defer onlineLicense.Close()
	}

	tlsIdentity, err := ensureTLSIdentity(cfg.TLSDir, cfg.TLSHosts)
	if err != nil {
		return fmt.Errorf("准备 HTTPS 证书失败: %w", err)
	}
	logger.Info("FaceSign HTTPS identity ready", "root_ca", tlsIdentity.CACertPath, "tls_dir", cfg.TLSDir)

	runtimePath, err := runtimeLibraryPath(cfg.AssetsPath)
	if err != nil {
		return err
	}
	modelPaths, err := models.ResolveBy(cfg.AssetsPath)
	if err != nil {
		return fmt.Errorf("准备 SCRFD + ArcFace 模型失败: %w", err)
	}
	logger.Info("FaceSign models ready", "backend", "scrfd-arcface", "directory", modelPaths.Directory)

	st, err := store.Open(cfg.DataPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}
	defer st.Close()

	engine, err := face.NewBy(runtimePath, modelPaths.Detector, modelPaths.Recognizer)
	if err != nil {
		return fmt.Errorf("启动人脸识别引擎失败: %w", err)
	}
	defer engine.Close()
	livenessEngine, err := liveness.New(modelPaths.Liveness)
	if err != nil {
		return fmt.Errorf("启动活体检测引擎失败: %w", err)
	}
	defer livenessEngine.Close()
	logger.Info("FaceSign liveness model active", "model", livenessEngine.ModelName(), "path", modelPaths.Liveness)

	personEngine, err := person.New(modelPaths.Person)
	if err != nil {
		return fmt.Errorf("启动人体检测引擎失败: %w", err)
	}
	defer personEngine.Close()

	if err := st.ActivateFaceModel(context.Background(), engine.ModelVersion()); err != nil {
		return fmt.Errorf("迁移人脸特征库到 %s 失败: %w", engine.ModelVersion(), err)
	}
	logger.Info("FaceSign face model active", "backend", engine.Backend(), "model_version", engine.ModelVersion())

	webServer, err := webapp.New(logger, st, engine, livenessEngine, personEngine, cfg.MatchThreshold, cfg.DetectionThreshold, version)
	if err != nil {
		return err
	}
	if onlineLicense != nil {
		webServer.SetLicenseManager(onlineLicense)
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-onlineLicense.Locked():
					logger.Warn("FaceSign authorization lease expired; camera and recognition work stopped")
					webServer.SuspendProtectedWork()
				}
			}
		}()
	}
	defer webServer.Close()

	appHandler := tlsBootstrapHandler(webServer.Handler(), tlsIdentity.CACertPath)
	httpHandler := http.Handler(appHandler)
	if cfg.HTTPRedirect {
		httpHandler = httpsRedirectHandler(appHandler, cfg.HTTPSListen)
	}
	if guard != nil {
		httpHandler = offlineauth.Protect(guard, httpHandler)
		appHandler = offlineauth.Protect(guard, appHandler)
	}
	httpServer := newHTTPServer(httpHandler)
	httpsServer := newHTTPServer(appHandler)

	httpListener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return fmt.Errorf("HTTP 端口 %s 无法监听: %w；很可能已有 FaceSign 或其他程序占用了 8080。便携版请先关闭旧实例；已注册为开机任务的版本请通过 FaceSignManager.exe 管理或升级", cfg.Listen, err)
	}
	defer httpListener.Close()

	var httpsListener net.Listener
	httpsListener, err = net.Listen("tcp", cfg.HTTPSListen)
	if err != nil {
		if cfg.HTTPRedirect {
			return fmt.Errorf("HTTPS 端口 %s 无法监听: %w；服务器模式必须启用 HTTPS，请检查 8443 是否被旧 FaceSign、IIS 或其他程序占用", cfg.HTTPSListen, err)
		}
		logger.Warn("HTTPS port unavailable; local portable mode will continue on HTTP", "listen", cfg.HTTPSListen, "error", err)
		httpsListener = nil
	} else {
		defer httpsListener.Close()
	}

	done := make(chan error, 2)
	var licenseFailed <-chan error
	if guard != nil {
		requestCtx, cancelRequests := context.WithCancel(context.Background())
		defer cancelRequests()
		httpServer.BaseContext = func(net.Listener) context.Context { return requestCtx }
		httpsServer.BaseContext = httpServer.BaseContext
		failed := make(chan error, 1)
		licenseFailed = failed
		go func() {
			if err := offlineauth.Watch(ctx, guard, time.Second); err != nil {
				cancelRequests()
				failed <- err
			}
		}()
	}

	localURL := browserURL(cfg.Listen)
	if cfg.HTTPRedirect && httpsListener != nil {
		localURL = secureBrowserURL(cfg.HTTPSListen)
	}
	httpsListenLog := "disabled"
	if httpsListener != nil {
		httpsListenLog = httpsListener.Addr().String()
	}
	writeStartupInfo(filepath.Dir(cfg.DataPath), httpListener.Addr().String(), httpsListenLog, localURL, tlsIdentity.CACertPath)

	if httpsListener != nil {
		go func() {
			logger.Info("FaceSign HTTPS started", "version", version, "listen", httpsListener.Addr().String(), "url", secureBrowserURL(cfg.HTTPSListen), "database", cfg.DataPath, "device", "cpu")
			done <- httpsServer.ServeTLS(httpsListener, tlsIdentity.ServerCertPath, tlsIdentity.ServerKeyPath)
		}()
	}
	go func() {
		logger.Info("FaceSign HTTP started", "listen", httpListener.Addr().String(), "redirect_to_https", cfg.HTTPRedirect)
		done <- httpServer.Serve(httpListener)
	}()

	if cfg.OpenBrowser {
		go func() {
			time.Sleep(350 * time.Millisecond)
			if err := openURL(localURL + "?v=" + version); err != nil {
				logger.Warn("could not open browser automatically", "url", localURL, "error", err)
			}
		}()
	}

	select {
	case <-ctx.Done():
	case err := <-licenseFailed:
		logger.Warn("离线授权已失效，服务停止，请续期后重新启动", "error", err)
	case err := <-done:
		if httpsListener != nil {
			_ = httpsServer.Close()
		}
		_ = httpServer.Close()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var shutdownErr error
	if httpsListener != nil {
		shutdownErr = httpsServer.Shutdown(shutdownCtx)
	}
	return errors.Join(shutdownErr, httpServer.Shutdown(shutdownCtx))
}

func newHTTPServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}


func backgroundRequested(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "--background", "-background", "--background=true", "-background=true":
			return true
		case "--background=false", "-background=false":
			return false
		}
	}
	return false
}
