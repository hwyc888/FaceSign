package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/client"
	"github.com/hwyc888/FaceSign/internal/offlineauth"
)

func prepareOfflineAuth(cfg config, logger *slog.Logger) (guard *client.OfflineGuard, commandOnly bool, err error) {
	// Never silently start FaceSign without a Check Pass license.
	if !cfg.OfflineAuth {
		return nil, false, fmt.Errorf("FaceSign 必须启用授权检查")
	}
	if os.Getenv("FACESIGN_OFFLINE_PUBLIC_KEYS") != "" {
		return nil, false, fmt.Errorf("禁止通过环境变量替换可信授权公钥；必须使用固定签名公钥")
	}
	interactive := !cfg.Background && cfg.OpenBrowser
	createIdentity := cfg.OfflineRequest != "" || cfg.OfflinePortal || interactive
	license, err := offlineauth.Open(cfg.DataPath, "", createIdentity)
	if err != nil {
		return nil, false, fmt.Errorf("准备离线授权失败: %w", err)
	}
	switch {
	case cfg.OfflinePortal:
		logger.Info("启动临时设备授权页面", "listen", cfg.OfflinePortalListen)
		if portalErr := serveOfflineAuthorizationPortal(cfg, license, logger); portalErr != nil {
			return nil, true, fmt.Errorf("设备授权页面失败: %w", portalErr)
		}
		return nil, true, nil
	case cfg.OfflineRequest != "":
		if err := license.ExportRequest(cfg.OfflineRequest); err != nil {
			return nil, true, fmt.Errorf("导出离线授权申请失败: %w", err)
		}
		logger.Info("离线授权申请已导出", "file", cfg.OfflineRequest)
		return nil, true, nil
	case cfg.OfflineImport != "":
		expiry, err := license.Import(cfg.OfflineImport)
		if err != nil {
			return nil, true, fmt.Errorf("导入离线授权失败: %w", err)
		}
		logger.Info("离线授权已安装", "expires", expiry.Format(time.RFC3339))
		return nil, true, nil
	}

	guard, err = license.Guard()
	if err != nil {
		return nil, false, fmt.Errorf("初始化离线验证失败: %w", err)
	}
	grant, err := guard.Check()
	if err != nil {
		if !interactive {
			return nil, false, fmt.Errorf("离线验证失败，请通过 --offline-import 导入有效的授权文件: %w", err)
		}
		logger.Warn("离线授权需要激活或续期；FaceSign 业务服务尚未启动")
		if portalErr := awaitOfflineAuthorization(cfg, license, logger); portalErr != nil {
			return nil, false, fmt.Errorf("授权页面失败: %w", portalErr)
		}
		grant, err = guard.Check()
		if err != nil {
			return nil, false, fmt.Errorf("新授权验证失败: %w", err)
		}
	}
	logger.Info("离线授权验证通过", "expires", time.Unix(grant.ExpiresAt, 0).Format(time.RFC3339))
	return guard, false, nil
}
