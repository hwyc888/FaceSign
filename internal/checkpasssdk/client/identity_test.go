package client

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

func TestIdentityPersistenceAndCorruptionFailClosed(test *testing.T) {
	path := filepath.Join(test.TempDir(), "identity", "device.identity")
	first, err := LoadOrCreateIdentity(path)
	if err != nil {
		test.Fatal(err)
	}
	second, err := LoadOrCreateIdentity(path)
	if err != nil || !bytes.Equal(first, second) {
		test.Fatalf("identity changed on reopen: %v", err)
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		test.Fatal(err)
	}
	if runtime.GOOS == "windows" && bytes.Contains(stored, []byte(protocol.Encode(first.Seed()))) {
		test.Fatal("Windows persisted an unprotected device seed")
	}
	if err := os.WriteFile(path, []byte("corrupted identity"), 0600); err != nil {
		test.Fatal(err)
	}
	if _, err := LoadOrCreateIdentity(path); err == nil {
		test.Fatal("corrupt identity silently replaced")
	}
}

func TestSystemFingerprintIsStableAndNamespaced(test *testing.T) {
	first, err := SystemDeviceHash("test-product-one")
	if err != nil {
		test.Fatal(err)
	}
	second, err := SystemDeviceHash("test-product-one")
	if err != nil || first != second || !protocol.IsHex(first, 32) {
		test.Fatalf("unstable fingerprint: %v", err)
	}
	other, err := SystemDeviceHash("test-product-two")
	if err != nil || first == other {
		test.Fatalf("product namespace ignored: %v", err)
	}
}
