package client

import (
	"crypto"
	"crypto/ed25519"
	"fmt"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

const hostedURL = "https://118.178.133.127:8888"

// NewHosted uses the SDK's preset server origin and trusted Ed25519 receipt key.
// The application supplies its own device identity and calls Activate to start a session.
func NewHosted(deviceHash string, deviceKey crypto.Signer) (*Client, error) {
	return NewHostedWithTLSPins(deviceHash, deviceKey, nil)
}

// NewHostedWithTLSPins additionally checks trusted TLS public key fingerprints.
func NewHostedWithTLSPins(deviceHash string, deviceKey crypto.Signer, tlsServerPins []string) (*Client, error) {
	raw, err := protocol.Decode(hostedPublicKey, ed25519.PublicKeySize)
	if err != nil {
		return nil, fmt.Errorf("SDK 内置服务器公钥无效：%w", err)
	}
	key := ed25519.PublicKey(raw)
	return New(Config{
		BaseURL: hostedURL, DeviceHash: deviceHash, DeviceKey: deviceKey,
		ServerKeys:    map[string]ed25519.PublicKey{protocol.KeyID(key): key},
		TLSServerPins: tlsServerPins,
	})
}
