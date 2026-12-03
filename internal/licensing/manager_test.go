package licensing

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

type fakeSessionClient struct {
	mu            sync.Mutex
	allowed       bool
	heartbeatErr  error
	activateErr   error
	heartbeatCall int
	releaseCall   int
}

func (client *fakeSessionClient) Allowed() bool {
	client.mu.Lock()
	defer client.mu.Unlock()
	return client.allowed
}

func (client *fakeSessionClient) Status() (protocol.SessionResult, time.Duration) {
	client.mu.Lock()
	defer client.mu.Unlock()
	return protocol.SessionResult{
		Mode: "permanent", ServerTime: time.Now().Unix(),
		HeartbeatAfter: 20, LeaseUntil: time.Now().Add(50 * time.Second).Unix(),
	}, 50 * time.Second
}

func (client *fakeSessionClient) Activate(context.Context, string) (protocol.SessionResult, error) {
	client.mu.Lock()
	defer client.mu.Unlock()
	if client.activateErr != nil {
		return protocol.SessionResult{}, client.activateErr
	}
	client.allowed = true
	return protocol.SessionResult{Mode: "permanent", HeartbeatAfter: 20}, nil
}

func (client *fakeSessionClient) Heartbeat(context.Context) (protocol.SessionResult, error) {
	client.mu.Lock()
	defer client.mu.Unlock()
	client.heartbeatCall++
	if client.heartbeatErr != nil {
		return protocol.SessionResult{}, client.heartbeatErr
	}
	if !client.allowed {
		return protocol.SessionResult{}, context.DeadlineExceeded
	}
	return protocol.SessionResult{Mode: "permanent", HeartbeatAfter: 20}, nil
}

func (client *fakeSessionClient) Release(context.Context) error {
	client.mu.Lock()
	defer client.mu.Unlock()
	client.releaseCall++
	client.allowed = false
	return nil
}

func (*fakeSessionClient) CloseIdleConnections() {}

func testDeviceKey() ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
}

func newFakeManager(path, key string, remembered bool, fake *fakeSessionClient) *Manager {
	return newManager(path, "0123456789abcdef0123456789abcdef", testDeviceKey(), key, remembered,
		func(_ string, _ crypto.Signer) (sessionClient, error) { return fake, nil })
}

func TestRememberedCardKeyIsStoredAndActivationOpensGate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "license.key")
	fake := &fakeSessionClient{}
	manager := newFakeManager(path, "", false, fake)
	t.Cleanup(manager.Close)
	const cardKey = "CP-TEST-CARD-KEY-2026"
	if err := manager.Activate(context.Background(), cardKey, true); err != nil {
		t.Fatal(err)
	}
	status := manager.Status()
	if !status.Allowed || !status.Remembered {
		t.Fatalf("activation did not open and remember the license: %#v", status)
	}
	stored, remembered, err := loadCardKey(path)
	if err != nil || !remembered || stored != cardKey {
		t.Fatalf("saved card key mismatch: remembered=%v err=%v", remembered, err)
	}
	information, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkCardKeyPermissions(information); err != nil {
		t.Fatalf("stored card key permissions are unsafe: %v", err)
	}
}

func TestCardKeyIsNotStoredWhenRememberIsDisabled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "license.key")
	manager := newFakeManager(path, "", false, &fakeSessionClient{})
	t.Cleanup(manager.Close)
	if err := manager.Activate(context.Background(), "CP-SESSION-ONLY", false); err != nil {
		t.Fatal(err)
	}
	if _, remembered, err := loadCardKey(path); err != nil || remembered {
		t.Fatalf("unremembered card key was persisted: remembered=%v err=%v", remembered, err)
	}
	if !manager.Allowed() {
		t.Fatal("session-only activation should remain valid for this process")
	}
}

func TestStartAutomaticallyReactivatesRememberedCardKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "license.key")
	const cardKey = "CP-REMEMBERED-ON-START"
	if err := saveCardKey(path, cardKey); err != nil {
		t.Fatal(err)
	}
	stored, remembered, err := loadCardKey(path)
	if err != nil || !remembered {
		t.Fatalf("load saved key: remembered=%v err=%v", remembered, err)
	}
	fake := &fakeSessionClient{}
	manager := newFakeManager(path, stored, remembered, fake)
	if err := manager.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(manager.Close)
	if !manager.Allowed() {
		t.Fatalf("saved card key was not automatically activated: %#v", manager.Status())
	}
}

func TestSettingsEntryRequiresFreshHeartbeat(t *testing.T) {
	fake := &fakeSessionClient{allowed: true}
	manager := newFakeManager(filepath.Join(t.TempDir(), "license.key"), "CP-KEY", false, fake)
	manager.client = fake
	if err := manager.CheckEntry(context.Background()); err != nil {
		t.Fatalf("valid license was denied at settings entry: %v", err)
	}
	fake.mu.Lock()
	fake.heartbeatErr = errors.New("授权服务器不可用")
	fake.mu.Unlock()
	if err := manager.CheckEntry(context.Background()); err == nil {
		t.Fatal("settings entry succeeded without a fresh heartbeat")
	}
	if !manager.Allowed() {
		t.Fatal("a transient heartbeat failure must not extend or prematurely erase an unexpired lease")
	}
}

func TestExpiredLicenseNotifiesProtectedWorkLock(t *testing.T) {
	fake := &fakeSessionClient{allowed: true}
	manager := newFakeManager(filepath.Join(t.TempDir(), "license.key"), "CP-KEY", false, fake)
	manager.client = fake
	manager.wasAllowed = true
	fake.mu.Lock()
	fake.allowed = false
	fake.mu.Unlock()
	if manager.Allowed() {
		t.Fatal("expired license still allows protected work")
	}
	select {
	case <-manager.Locked():
	case <-time.After(time.Second):
		t.Fatal("license expiry did not notify protected work to stop")
	}
}

func TestForgetReleasesSessionAndRemovesRememberedKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "license.key")
	if err := saveCardKey(path, "CP-FORGET-ME"); err != nil {
		t.Fatal(err)
	}
	fake := &fakeSessionClient{allowed: true}
	manager := newFakeManager(path, "CP-FORGET-ME", true, fake)
	manager.client = fake
	if err := manager.Forget(context.Background()); err != nil {
		t.Fatal(err)
	}
	if manager.Allowed() || manager.Status().Remembered {
		t.Fatalf("forget did not close the license gate: %#v", manager.Status())
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("remembered key still exists after forget: %v", err)
	}
	fake.mu.Lock()
	releases := fake.releaseCall
	fake.mu.Unlock()
	if releases != 1 {
		t.Fatalf("release calls=%d want=1", releases)
	}
}
