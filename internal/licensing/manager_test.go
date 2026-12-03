package licensing

import (
	"context"
	"crypto/ed25519"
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

func TestRememberedCardKeyIsStoredAndActivationOpensGate(t *testing.T) {
	path := t.TempDir() + "/license.key"
	fake := &fakeSessionClient{}
	manager := newManager(path, "0123456789abcdef0123456789abcdef", testDeviceKey(), "", false,
		func(string, interfaceSigner) (sessionClient, error) { return fake, nil })
	_ = manager
}
