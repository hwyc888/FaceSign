package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type config struct {
	Listen             string
	HTTPSListen        string
	TLSDir             string
	TLSHosts           string
	HTTPRedirect       bool
	DataPath           string
	AssetsPath         string
	MatchThreshold     float64
	DetectionThreshold float64
	OpenBrowser        bool
	Background         bool
	OfflineAuth        bool
	OfflineRequest     string
	OfflineImport      string
	OfflinePortal      bool
	OfflinePortalListen string
}

func loadConfig() (config, error) {
	exe, err := os.Executable()
	if err != nil {
		return config{}, err
	}
	base := filepath.Dir(exe)

	var cfg config
	if setting := os.Getenv("FACESIGN_OFFLINE_AUTH"); setting != "" {
		cfg.OfflineAuth, err = strconv.ParseBool(setting)
		if err != nil {
			return config{}, fmt.Errorf("FACESIGN_OFFLINE_AUTH must be true or false: %w", err)
		}
	}
	flag.StringVar(&cfg.Listen, "listen", "0.0.0.0:8080", "HTTP listen address")
	flag.StringVar(&cfg.HTTPSListen, "https-listen", "0.0.0.0:8443", "HTTPS listen address")
	flag.StringVar(&cfg.TLSDir, "tls-dir", filepath.Join(base, "tls"), "directory containing the persistent FaceSign CA and server certificate")
	flag.StringVar(&cfg.TLSHosts, "tls-hosts", "", "additional comma-separated DNS names or IP addresses for the HTTPS certificate")
	flag.BoolVar(&cfg.HTTPRedirect, "http-redirect", false, "redirect HTTP requests to HTTPS except the root CA download")
	flag.StringVar(&cfg.DataPath, "data", filepath.Join(base, "data", "facesign.db"), "SQLite database path")
	flag.StringVar(&cfg.AssetsPath, "assets", base, "directory containing ONNX Runtime and models")
	flag.Float64Var(&cfg.MatchThreshold, "match-threshold", 0.68, "face match threshold from 0 to 1")
	flag.Float64Var(&cfg.DetectionThreshold, "detection-threshold", 0.50, "SCRFD face detection threshold from 0 to 1")
	flag.BoolVar(&cfg.OpenBrowser, "open-browser", true, "open the local FaceSign page after startup")
	flag.BoolVar(&cfg.Background, "background", false, "hide the Windows console when running as a registered background task")
	flag.BoolVar(&cfg.OfflineAuth, "offline-auth", true, "require a valid Check Pass offline license (mandatory)")
	flag.StringVar(&cfg.OfflineRequest, "offline-request", "", "export a device authorization request to a .cpreq file and exit")
	flag.StringVar(&cfg.OfflineImport, "offline-import", "", "verify and install a .cplic license file and exit")
	flag.BoolVar(&cfg.OfflinePortal, "offline-portal", false, "open a temporary web page to export this device request and import a signed .cplic license")
	flag.StringVar(&cfg.OfflinePortalListen, "offline-portal-listen", "0.0.0.0:8765", "temporary offline authorization page listen address")
	flag.Parse()

	// A license is required for every normal FaceSign startup. Keep the old
	// flag for installed tasks, but never accept a disabled license gate.
	if !cfg.OfflineAuth && cfg.OfflineRequest == "" && cfg.OfflineImport == "" && !cfg.OfflinePortal {
		return config{}, fmt.Errorf("FaceSign 授权验证不可关闭，请先导入 Check Pass 授权文件")
	}
	cfg.OfflineAuth = true
	if cfg.OfflineRequest != "" && cfg.OfflineImport != "" {
		return config{}, fmt.Errorf("offline-request and offline-import must be run separately")
	}
	if cfg.OfflinePortal && (cfg.OfflineRequest != "" || cfg.OfflineImport != "") {
		return config{}, fmt.Errorf("offline-portal cannot be combined with offline-request or offline-import")
	}
	if cfg.OfflinePortal && cfg.OfflinePortalListen == "" {
		return config{}, fmt.Errorf("offline-portal-listen cannot be empty")
	}
	if cfg.MatchThreshold <= 0 || cfg.MatchThreshold >= 1 {
		return config{}, fmt.Errorf("match-threshold must be between 0 and 1")
	}
	if cfg.DetectionThreshold <= 0 || cfg.DetectionThreshold >= 1 {
		return config{}, fmt.Errorf("detection-threshold must be between 0 and 1")
	}
	if cfg.Listen == "" {
		return config{}, fmt.Errorf("listen cannot be empty")
	}
	if cfg.HTTPSListen == "" {
		return config{}, fmt.Errorf("https-listen cannot be empty")
	}
	if cfg.TLSDir == "" {
		return config{}, fmt.Errorf("tls-dir cannot be empty")
	}
	return cfg, nil
}
