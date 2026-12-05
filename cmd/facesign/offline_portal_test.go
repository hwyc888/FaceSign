package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
	"github.com/hwyc888/FaceSign/internal/offlineauth"
)

func TestOfflineAuthorizationPortalExportsRequestAndImportsSignedLicense(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "facesign.db")
	serverPublic, serverPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	license, err := offlineauth.Open(dataPath, protocol.Encode(serverPublic), true)
	if err != nil {
		t.Fatal(err)
	}
	deviceRequest, err := license.Request()
	if err != nil {
		t.Fatal(err)
	}
	device, err := protocol.VerifyOfflineRequest(string(deviceRequest))
	if err != nil {
		t.Fatal(err)
	}

	accepted := make(chan struct{})
	handler := offlineAuthorizationHandler(config{DataPath: dataPath}, license, deviceRequest, device.DeviceHash, "test-token", accepted)
	basePath := "/activate/test-token"

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, basePath, nil))
	if page.Code != http.StatusOK ||
		!strings.Contains(page.Body.String(), basePath+"/device-request") ||
		!strings.Contains(page.Body.String(), basePath+"/import") ||
		!strings.Contains(page.Body.String(), device.DeviceHash) {
		t.Fatalf("activation page did not contain tokenized request/import links: status=%d body=%s", page.Code, page.Body.String())
	}

	requestDownload := httptest.NewRecorder()
	handler.ServeHTTP(requestDownload, httptest.NewRequest(http.MethodGet, basePath+"/device-request", nil))
	if requestDownload.Code != http.StatusOK || !bytes.Equal(requestDownload.Body.Bytes(), deviceRequest) {
		t.Fatalf("device request download mismatch: status=%d", requestDownload.Code)
	}

	now := time.Now().Unix()
	grant, err := protocol.SignOfflineGrant(protocol.OfflineGrant{
		Device: device, IssuedAt: now - 1, ExpiresAt: now + 3600,
	}, serverPrivate)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("license", "facesign.cplic")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(file, grant); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("token", "test-token"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	importRequest := httptest.NewRequest(http.MethodPost, basePath+"/import", &body)
	importRequest.Host = "facesign.test"
	importRequest.Header.Set("Origin", "http://different-host.example.test")
	importRequest.Header.Set("Content-Type", writer.FormDataContentType())
	importResponse := httptest.NewRecorder()
	handler.ServeHTTP(importResponse, importRequest)
	if importResponse.Code != http.StatusOK || !strings.Contains(importResponse.Body.String(), "授权导入成功") {
		t.Fatalf("valid signed license import failed: status=%d body=%s", importResponse.Code, importResponse.Body.String())
	}
	select {
	case <-accepted:
	default:
		t.Fatal("successful license import did not signal the activation portal")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dataPath), "check-pass", "facesign.cplic")); err != nil {
		t.Fatalf("license was not stored in persistent Check Pass directory: %v", err)
	}
}

func TestOfflineAuthorizationPortalRejectsInvalidCapabilityToken(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "facesign.db")
	serverPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	license, err := offlineauth.Open(dataPath, protocol.Encode(serverPublic), true)
	if err != nil {
		t.Fatal(err)
	}
	request, err := license.Request()
	if err != nil {
		t.Fatal(err)
	}
	device, err := protocol.VerifyOfflineRequest(string(request))
	if err != nil {
		t.Fatal(err)
	}
	handler := offlineAuthorizationHandler(config{DataPath: dataPath}, license, request, device.DeviceHash, "real-token", make(chan struct{}))
	req := httptest.NewRequest(http.MethodPost, "/activate/real-token/import", strings.NewReader("ignored"))
	req.Host = "facesign.test"
	req.Header.Set("Origin", "http://attacker.test")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != http.StatusForbidden {
		t.Fatalf("invalid capability token status=%d, want %d", response.Code, http.StatusForbidden)
	}
	if !strings.Contains(response.Body.String(), "令牌无效") {
		t.Fatalf("unexpected invalid-token response: %s", response.Body.String())
	}
}

func TestOfflinePortalURLsListReachableInterfaceAddresses(t *testing.T) {
	urls := offlinePortalURLs(&net.TCPAddr{IP: net.IPv4zero, Port: 8765}, "/activate/token")
	if len(urls) == 0 {
		t.Fatal("wildcard listener did not produce any activation URL")
	}
	for _, value := range urls {
		if !strings.HasPrefix(value, "http://") || !strings.HasSuffix(value, "/activate/token") {
			t.Fatalf("unexpected activation URL: %q", value)
		}
	}
}
