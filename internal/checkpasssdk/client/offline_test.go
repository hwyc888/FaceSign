package client

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

func TestOfflineGuardRereadsSignedFile(t *testing.T) {
	serverPublic, serverKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, deviceKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const product = "test.product"
	hash := protocol.Hash([]byte("this device"))
	device, err := protocol.OfflineIdentity(product, hash, deviceKey)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.cplic")
	guard, err := NewOfflineGuard(path, product, hash, deviceKey, serverPublic)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	sign := func(device protocol.OfflineDevice, start, end int64) string {
		t.Helper()
		file, err := protocol.SignOfflineGrant(protocol.OfflineGrant{Device: device, IssuedAt: start, ExpiresAt: end}, serverKey)
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	valid := sign(device, now-1, now+3600)
	parts := strings.Split(valid, ".")
	// Change signed data without changing its canonical encoding.
	if parts[1][0] == 'A' {
		parts[1] = "B" + parts[1][1:]
	} else {
		parts[1] = "A" + parts[1][1:]
	}
	tampered := strings.Join(parts, ".")
	otherDevice, otherProduct, otherIdentity := device, device, device
	otherDevice.DeviceHash = protocol.Hash([]byte("another device"))
	otherProduct.Product = "another.product"
	otherIdentity.PublicKey = protocol.Encode(serverPublic)
	write := func(contents string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for name, invalid := range map[string]string{
		"edited": tampered, "appended": valid + "\n", "invalid size": strings.Repeat("x", protocol.MaxOfflineFileSize+1),
		"wrong machine": sign(otherDevice, now-1, now+3600), "wrong product": sign(otherProduct, now-1, now+3600),
		"wrong device key": sign(otherIdentity, now-1, now+3600), "expired": sign(device, now-120, now-1),
	} {
		t.Run(name, func(t *testing.T) {
			write(valid)
			if _, err := guard.Check(); err != nil {
				t.Fatal(err)
			}
			write(invalid)
			if _, err := guard.Check(); err == nil {
				t.Fatal("accepted a replaced or invalid offline file")
			}
		})
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := guard.Check(); err == nil {
		t.Fatal("accepted a missing file")
	}
}

func TestOfflineGuardAcceptsBothKeysDuringRotation(t *testing.T) {
	oldPublic, oldPrivate, _ := ed25519.GenerateKey(rand.Reader)
	newPublic, newPrivate, _ := ed25519.GenerateKey(rand.Reader)
	_, unknownPrivate, _ := ed25519.GenerateKey(rand.Reader)
	_, deviceKey, _ := ed25519.GenerateKey(rand.Reader)
	const product = "offline.rotation"
	deviceHash := protocol.Hash([]byte(product))
	device, err := protocol.OfflineIdentity(product, deviceHash, deviceKey)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.cplic")
	transition, err := NewOfflineGuardWithServerKeys(path, product, deviceHash, deviceKey, []ed25519.PublicKey{newPublic, oldPublic})
	if err != nil {
		t.Fatal(err)
	}
	replaced, err := NewOfflineGuard(path, product, deviceHash, deviceKey, newPublic)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	for _, sample := range []struct {
		name    string
		private ed25519.PrivateKey
		overlap bool
		newOnly bool
	}{
		{"old", oldPrivate, true, false},
		{"new", newPrivate, true, true},
		{"unknown", unknownPrivate, false, false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			file, err := protocol.SignOfflineGrant(protocol.OfflineGrant{Device: device, IssuedAt: now - 1, ExpiresAt: now + 3600}, sample.private)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(file), 0600); err != nil {
				t.Fatal(err)
			}
			if grant, err := transition.Check(); (err == nil) != sample.overlap || (err == nil && grant.ExpiresAt != now+3600) {
				t.Fatalf("unexpected overlap result: %v", err)
			}
			if _, err := replaced.Check(); (err == nil) != sample.newOnly {
				t.Fatalf("unexpected new-only result: %v", err)
			}
		})
	}
}
