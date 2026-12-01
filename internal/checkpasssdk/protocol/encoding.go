package protocol

import (
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

func Hash(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func IsHex(value string, byteLength int) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == byteLength && value == hex.EncodeToString(decoded)
}

func Encode(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }

func Decode(value string, size int) ([]byte, error) {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(decoded) != size || Encode(decoded) != value {
		return nil, errors.New("base64url 值或长度无效")
	}
	return decoded, nil
}

func signerPublicKey(signer crypto.Signer) (ed25519.PublicKey, error) {
	if signer != nil {
		if privateKey, ok := signer.(ed25519.PrivateKey); !ok || len(privateKey) == ed25519.PrivateKeySize {
			if key, ok := signer.Public().(ed25519.PublicKey); ok && len(key) == ed25519.PublicKeySize {
				return key, nil
			}
		}
	}
	return nil, errors.New("需要有效的 Ed25519 签名密钥")
}
