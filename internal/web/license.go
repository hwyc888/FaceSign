package web

import (
	"errors"
	"net/http"
	"strings"

	"github.com/hwyc888/FaceSign/internal/licensing"
)

func (s *Server) SetLicenseManager(manager *licensing.Manager) {
	s.license = manager
}

func (s *Server) licenseMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.license == nil || s.license.Allowed() || isLicensePublicPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			s.licensePage(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusPaymentRequired, errors.New("FaceSign 尚未获得有效授权，请先完成软件认证"))
			return
		}
		http.Error(w, "FaceSign license required", http.StatusPaymentRequired)
	})
}

func isLicensePublicPath(path string) bool {
	switch path {
	case "/api/license/status", "/api/license/activate", "/api/license/check", "/api/license/forget", "/js/license.js":
		return true
	default:
		return false
	}
}

func (s *Server) licensePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	page, err := assets.ReadFile("assets/license.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, errors.New("无法读取授权页面"))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(page)
	}
}

func (s *Server) licenseStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	if s.license == nil {
		// Explicit offline-auth mode is already enforced by offlineauth.Protect.
		writeJSON(w, http.StatusOK, licensing.Status{Mode: "offline", Allowed: true})
		return
	}
	writeJSON(w, http.StatusOK, s.license.Status())
}

func (s *Server) licenseActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	if r.TLS == nil && !requestIsLoopback(r) {
		writeError(w, http.StatusForbidden, errors.New("远程激活必须使用 HTTPS 地址"))
		return
	}
	if s.license == nil {
		writeError(w, http.StatusServiceUnavailable, errors.New("在线授权管理器未初始化"))
		return
	}
	var input struct {
		Key      string `json:"key"`
		Remember bool   `json:"remember"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.license.Activate(r.Context(), input.Key, input.Remember); err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}
	writeJSON(w, http.StatusOK, s.license.Status())
}

func (s *Server) licenseCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	if s.license == nil {
		// The outer offline-auth guard validates the signed .cplic grant.
		writeJSON(w, http.StatusOK, licensing.Status{Mode: "offline", Allowed: true})
		return
	}
	if err := s.license.CheckEntry(r.Context()); err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}
	writeJSON(w, http.StatusOK, s.license.Status())
}

func (s *Server) licenseForget(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	if r.TLS == nil && !requestIsLoopback(r) {
		writeError(w, http.StatusForbidden, errors.New("远程清除认证码必须使用 HTTPS 地址"))
		return
	}
	if s.license == nil {
		writeError(w, http.StatusServiceUnavailable, errors.New("在线授权管理器未初始化"))
		return
	}
	var input struct{}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.license.Forget(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.license.Status())
}
