package client

import (
	"crypto/ed25519"
	"testing"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

func TestNewHostedPinsTheConfiguredAuthority(t *testing.T) {
	deviceKey := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
	licensingClient, err := NewHosted(protocol.NewNonce(), deviceKey)
	if err != nil {
		t.Fatal(err)
	}
	defer licensingClient.CloseIdleConnections()
	if licensingClient.baseURL != "https://118.178.133.127:8888" || len(licensingClient.serverKeys) != 1 {
		t.Fatal("hosted SDK must use the configured HTTPS origin and one trusted key")
	}
	for id, key := range licensingClient.serverKeys {
		if protocol.Encode(key) != "fLcrMhToo60ft-eMaJovB7ckaAI6R0NthI20bFD75Kw" || id != protocol.KeyID(key) {
			t.Fatal("hosted SDK pin does not match the configured signing key")
		}
	}
	if licensingClient.Allowed() {
		t.Fatal("a fresh client must complete activation before granting access")
	}
}
