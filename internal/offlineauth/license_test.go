package offlineauth

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

func TestOfflineAuthorizationFlow(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "facesign.db")
	public, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pin := protocol.Encode(public)
	if _, err := Open(dataPath, pin, false); err == nil {
		t.Fatal("startup without enrollment must fail")
	}
	license, err := Open(dataPath, pin, true)
	if err != nil {
		t.Fatal(err)
	}
	requestPath := filepath.Join(dir, "facesign.cpreq")
	if err := license.ExportRequest(requestPath); err != nil {
		t.Fatal(err)
	}
	requestBytes, err := os.ReadFile(requestPath)
	if err != nil {
		t.Fatal(err)
	}
	device, err := protocol.VerifyOfflineRequest(string(requestBytes))
	if err != nil || device.Product != "facesign" {
		t.Fatalf("invalid FaceSign device request: %v", err)
	}
	license, err = Open(dataPath, pin, false)
	if err != nil {
		t.Fatal(err)
	}
	guard, err := license.Guard()
	if err != nil {
		t.Fatal(err)
	}
	handler := Protect(guard, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	checkStatus := func(expected int) {
		t.Helper()
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			for _, path := range []string{"/", "/api/auth/login", "/api/settings", "/api/recognize"} {
				recorder := httptest.NewRecorder()
				handler.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
				if recorder.Code != expected {
					t.Fatalf("%s %s: got %d, want %d", method, path, recorder.Code, expected)
				}
			}
		}
	}
	checkStatus(http.StatusServiceUnavailable)
	samplePath := filepath.Join(dir, "sample.cplic")
	now := time.Now().Unix()
	writeGrant := func(device protocol.OfflineDevice, start, end int64) []byte {
		t.Helper()
		file, err := protocol.SignOfflineGrant(protocol.OfflineGrant{
			Device: device, IssuedAt: start, ExpiresAt: end,
		}, signer)
		if err != nil {
			t.Fatal(err)
		}
		data := []byte(file)
		if err := os.WriteFile(samplePath, data, 0600); err != nil {
			t.Fatal(err)
		}
		return data
	}
	valid := writeGrant(device, now-5, now+3600)
	if expiry, err := license.Import(samplePath); err != nil || expiry.Unix() != now+3600 {
		t.Fatalf("valid import failed: %v", err)
	}
	checkStatus(http.StatusNoContent)

	other := device
	other.DeviceHash = protocol.Hash([]byte("different host"))
	for _, tc := range []struct {
		name       string
		device     protocol.OfflineDevice
		start, end int64
	}{
		{"wrong device", other, now - 5, now + 60},
		{"expired", device, now - 60, now - 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeGrant(tc.device, tc.start, tc.end)
			if _, err := license.Import(samplePath); err == nil {
				t.Fatal("invalid replacement accepted")
			}
			current, err := os.ReadFile(license.path)
			if err != nil || !bytes.Equal(current, valid) {
				t.Fatalf("valid license lost after failed renewal: %v", err)
			}
		})
	}

	writeGrant(device, now-5, now+7200)
	if expiry, err := license.Import(samplePath); err != nil || expiry.Unix() != now+7200 {
		t.Fatalf("renewal failed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	lost := make(chan error, 1)
	go func() { lost <- Watch(ctx, guard, 10*time.Millisecond) }()
	if err := os.Remove(license.path); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-lost:
		if err == nil {
			t.Fatal("watcher did not detect loss of authorization")
		}
	case <-ctx.Done():
		t.Fatal("watcher did not stop")
	}
	checkStatus(http.StatusServiceUnavailable)
}
