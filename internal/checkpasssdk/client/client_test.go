package client

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

type mockAuthority struct {
	mutex       sync.Mutex
	privateKey  ed25519.PrivateKey
	lastReceipt protocol.SignedReceipt
	attack      string
	status      int
}

func (authority *mockAuthority) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	authority.mutex.Lock()
	defer authority.mutex.Unlock()
	if authority.status != 0 {
		writer.WriteHeader(authority.status)
		json.NewEncoder(writer).Encode(map[string]any{"error": map[string]string{"code": "disabled", "message": "disabled"}})
		return
	}
	if request.URL.Path == "/api/v2/challenge" {
		json.NewEncoder(writer).Encode(protocol.Challenge{ID: protocol.NewNonce(), ExpiresAt: time.Now().Unix() + 30})
		return
	}
	var proof protocol.Request
	if err := json.NewDecoder(request.Body).Decode(&proof); err != nil || !protocol.VerifyRequest(proof) {
		writer.WriteHeader(401)
		return
	}
	currentTime := time.Now().Unix()
	result := protocol.SessionResult{LicenseID: proof.Operation.LicenseID, Mode: "permanent",
		ServerTime: currentTime, LeaseUntil: currentTime + 60, HeartbeatAfter: 20}
	if proof.Operation.Action == "activate" {
		result.LicenseID, result.SessionToken = protocol.NewNonce(), protocol.NewNonce()
	}
	if proof.Operation.Action == "release" {
		result.LeaseUntil = 0
	}
	if authority.attack == "oversized_lease" {
		result.LeaseUntil = currentTime + 3600
	}
	if authority.attack == "short_lease" {
		result.LeaseUntil = currentTime + 1
		result.HeartbeatAfter = 1
	}
	receipt := protocol.SignReceipt(authority.privateKey, proof, result)
	switch authority.attack {
	case "tamper":
		receipt.Payload = protocol.Encode([]byte("{\"version\":2,\"result\":{\"mode\":\"permanent\"}}"))
	case "replay":
		receipt = authority.lastReceipt
	case "wrong_key":
		_, attackerKey, _ := ed25519.GenerateKey(rand.Reader)
		receipt = protocol.SignReceipt(attackerKey, proof, result)
	}
	authority.lastReceipt = receipt
	json.NewEncoder(writer).Encode(receipt)
}

func newMockClient(test *testing.T) (*Client, *mockAuthority) {
	test.Helper()
	serverPublic, serverPrivate, _ := ed25519.GenerateKey(rand.Reader)
	_, devicePrivate, _ := ed25519.GenerateKey(rand.Reader)
	authority := &mockAuthority{privateKey: serverPrivate}
	server := httptest.NewServer(authority)
	test.Cleanup(server.Close)
	licensingClient, err := New(Config{BaseURL: server.URL, DeviceHash: protocol.NewNonce(), DeviceKey: devicePrivate,
		ServerKeys: map[string]ed25519.PublicKey{protocol.KeyID(serverPublic): serverPublic}})
	if err != nil {
		test.Fatal(err)
	}
	test.Cleanup(licensingClient.CloseIdleConnections)
	return licensingClient, authority
}

func TestSDKRejectsForgeryReplayAndInvalidSignedLease(test *testing.T) {
	for _, attack := range []string{"tamper", "replay", "wrong_key", "oversized_lease", "short_lease"} {
		test.Run(attack, func(test *testing.T) {
			licensingClient, authority := newMockClient(test)
			if _, err := licensingClient.Activate(context.Background(), "CP-"+protocol.NewNonce()); err != nil || !licensingClient.Allowed() {
				test.Fatalf("initial activation failed: %v", err)
			}
			authority.mutex.Lock()
			authority.attack = attack
			authority.mutex.Unlock()
			if _, err := licensingClient.Heartbeat(context.Background()); err == nil || licensingClient.Allowed() {
				test.Fatalf("SDK accepted %s or kept authorization: %v", attack, err)
			}
		})
	}
}

func TestSDKNetworkFailureNeverExtendsDeadlineAndReleaseFailsClosed(test *testing.T) {
	licensingClient, authority := newMockClient(test)
	ctx := context.Background()
	if _, err := licensingClient.Activate(ctx, "CP-"+protocol.NewNonce()); err != nil {
		test.Fatal(err)
	}
	originalDeadline := licensingClient.deadline
	authority.mutex.Lock()
	authority.status = 503
	authority.mutex.Unlock()
	if _, err := licensingClient.Heartbeat(ctx); err == nil || licensingClient.deadline != originalDeadline {
		test.Fatal("server failure extended or replaced local deadline")
	}
	if !licensingClient.Allowed() {
		test.Fatal("transient failure prematurely discarded valid existing lease")
	}
	licensingClient.state.Lock()
	licensingClient.deadline = time.Now().Add(-time.Second)
	licensingClient.state.Unlock()
	if licensingClient.Allowed() {
		test.Fatal("expired local lease still allowed work")
	}
	if err := licensingClient.Release(ctx); err == nil || licensingClient.Allowed() {
		test.Fatal("failed release did not stop work")
	}
}

func TestSDKRejectsUnsafeConfigurationAndRedirects(test *testing.T) {
	publicKey, privateKey, _ := ed25519.GenerateKey(rand.Reader)
	config := Config{DeviceHash: protocol.NewNonce(), DeviceKey: privateKey,
		ServerKeys: map[string]ed25519.PublicKey{protocol.KeyID(publicKey): publicKey}}
	for _, origin := range []string{"http://example.com", "https://user:password@example.com", "https://example.com/path", "file:///etc/passwd"} {
		config.BaseURL = origin
		if _, err := New(config); err == nil {
			test.Fatalf("unsafe origin accepted: %s", origin)
		}
	}
	redirectTargetCalls := 0
	target := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		redirectTargetCalls++
		writer.WriteHeader(500)
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	config.BaseURL = redirect.URL
	licensingClient, err := New(config)
	if err != nil {
		test.Fatal(err)
	}
	defer licensingClient.CloseIdleConnections()
	if _, err := licensingClient.Activate(context.Background(), "CP-"+protocol.NewNonce()); err == nil || !strings.Contains(err.Error(), "307") {
		test.Fatalf("redirect was not rejected: %v", err)
	}
	if redirectTargetCalls != 0 {
		test.Fatal("secret-bearing request followed a redirect")
	}
}

func TestSDKSuspendInclusiveClockExpiresWhileProcessClockHasTime(test *testing.T) {
	licensingClient, _ := newMockClient(test)
	bootTime := time.Hour
	licensingClient.bootClock = func() (time.Duration, error) { return bootTime, nil }
	if _, err := licensingClient.Activate(context.Background(), "CP-"+protocol.NewNonce()); err != nil {
		test.Fatal(err)
	}
	bootTime += 2 * time.Minute
	if !time.Now().Before(licensingClient.deadline) {
		test.Fatal("test setup unexpectedly consumed the process-clock lease")
	}
	if licensingClient.Allowed() {
		test.Fatal("suspended time extended authorization")
	}
	if _, remaining := licensingClient.Status(); remaining != 0 {
		test.Fatalf("status ignored elapsed sleep time: %v", remaining)
	}
}

func TestSDKVerifiesTLSPinBeforeSendingLicense(test *testing.T) {
	serverPublic, serverPrivate, _ := ed25519.GenerateKey(rand.Reader)
	_, devicePrivate, _ := ed25519.GenerateKey(rand.Reader)
	authority := &mockAuthority{privateKey: serverPrivate}
	var received atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		received.Add(1)
		authority.ServeHTTP(writer, request)
	}))
	test.Cleanup(server.Close)
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	fingerprint := sha256.Sum256(server.Certificate().RawSubjectPublicKeyInfo)
	correct, wrong := protocol.Encode(fingerprint[:]), protocol.Encode(make([]byte, sha256.Size))
	for _, sample := range []struct {
		name    string
		pins    []string
		roots   *x509.CertPool
		success bool
	}{
		{"wrong pin and trusted certificate", []string{wrong}, roots, false},
		{"correct pin and untrusted certificate", []string{correct}, x509.NewCertPool(), false},
		{"matching backup pin", []string{wrong, correct}, roots, true},
	} {
		test.Run(sample.name, func(test *testing.T) {
			received.Store(0)
			config := Config{BaseURL: server.URL, DeviceHash: protocol.NewNonce(), DeviceKey: devicePrivate,
				ServerKeys: map[string]ed25519.PublicKey{protocol.KeyID(serverPublic): serverPublic},
				RootCAs:    sample.roots, TLSServerPins: sample.pins}
			licensingClient, err := New(config)
			if err != nil {
				test.Fatal(err)
			}
			defer licensingClient.CloseIdleConnections()
			_, err = licensingClient.Activate(test.Context(), "CP-"+protocol.NewNonce())
			if (err == nil) != sample.success || licensingClient.Allowed() != sample.success {
				test.Fatalf("unexpected TLS verification outcome: %v", err)
			}
			if !sample.success && received.Load() != 0 {
				test.Fatal("a rejected TLS connection received a request")
			}
		})
	}
}

func TestTLSIdentityFailureClosesActiveLease(test *testing.T) {
	licensingClient, _ := newMockClient(test)
	if _, err := licensingClient.Activate(test.Context(), "CP-"+protocol.NewNonce()); err != nil {
		test.Fatal(err)
	}
	if err := licensingClient.handleError(errTLSServerIdentity); !errors.Is(err, errTLSServerIdentity) || licensingClient.Allowed() {
		test.Fatal("TLS public key mismatch did not close the authorization gate")
	}
}
