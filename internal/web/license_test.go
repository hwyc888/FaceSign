package web

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hwyc888/FaceSign/internal/licensing"
)

func newLicenseGateTestServer(t *testing.T) http.Handler {
	t.Helper()
	manager, err := licensing.Open(filepath.Join(t.TempDir(), "facesign.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(manager.Close)
	staticFiles, err := fs.Sub(assets, "assets")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		static:  http.FileServer(http.FS(staticFiles)),
		license: manager,
	}
	return server.Handler()
}

func TestLicenseGateShowsActivationPageBeforeApplication(t *testing.T) {
	handler := newLicenseGateTestServer(t)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("license page status=%d body=%s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "请先完成软件认证") ||
		!strings.Contains(response.Body.String(), "licenseKey") {
		t.Fatal("unauthorized startup did not render the activation page")
	}
	if strings.Contains(response.Body.String(), "学生管理") {
		t.Fatal("main application page was exposed before authorization")
	}
}

func TestLicenseGateAllowsOnlyLicenseAssetsAndBlocksBusinessAPIs(t *testing.T) {
	handler := newLicenseGateTestServer(t)
	for _, item := range []struct {
		path string
		want int
	}{
		{"/js/license.js", http.StatusOK},
		{"/js/core.js", http.StatusPaymentRequired},
		{"/api/students", http.StatusPaymentRequired},
		{"/api/settings", http.StatusPaymentRequired},
	} {
		request := httptest.NewRequest(http.MethodGet, item.path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != item.want {
			t.Fatalf("%s status=%d want=%d body=%s", item.path, response.Code, item.want, response.Body.String())
		}
	}
}

func TestLicenseStatusAndActivationEndpointsRemainPublicBeforeActivation(t *testing.T) {
	handler := newLicenseGateTestServer(t)
	request := httptest.NewRequest(http.MethodGet, "/api/license/status", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "\"allowed\":false") {
		t.Fatalf("license status endpoint not available before activation: %d %s", response.Code, response.Body.String())
	}

	check := httptest.NewRequest(http.MethodPost, "/api/license/check", strings.NewReader("{}"))
	checkResponse := httptest.NewRecorder()
	handler.ServeHTTP(checkResponse, check)
	if checkResponse.Code != http.StatusForbidden {
		t.Fatalf("settings authorization check status=%d want=%d body=%s", checkResponse.Code, http.StatusForbidden, checkResponse.Body.String())
	}
}
