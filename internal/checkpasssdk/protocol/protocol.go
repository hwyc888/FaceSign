// Package protocol defines the versioned, domain-separated Check Pass wire format.
package protocol

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
)

const Version = 2
const MaximumLeaseSeconds = int64(60)
const ChallengeLifetimeSeconds = int64(30)

// Operation field order and JSON tags are part of the v2 signing format.
// Non-Go implementations must serialize all fields, including empty strings,
// in this order with Go encoding/json string escaping.
type Operation struct {
	Version      int    `json:"version"`
	Action       string `json:"action"`
	Key          string `json:"key"`
	LicenseID    string `json:"license_id"`
	SessionToken string `json:"session_token"`
	DeviceHash   string `json:"device_hash"`
	PublicKey    string `json:"public_key"`
	RequestNonce string `json:"request_nonce"`
}

type Challenge struct {
	ID        string `json:"id"`
	ExpiresAt int64  `json:"expires_at"`
}

type Request struct {
	ChallengeID string    `json:"challenge_id"`
	Operation   Operation `json:"operation"`
	Signature   string    `json:"signature"`
}

type SessionResult struct {
	LicenseID        string `json:"license_id"`
	SessionToken     string `json:"session_token,omitempty"`
	Mode             string `json:"mode"`
	ExpiresAt        int64  `json:"expires_at"`
	RemainingSeconds int64  `json:"remaining_seconds"`
	LeaseUntil       int64  `json:"lease_until"`
	ServerTime       int64  `json:"server_time"`
	HeartbeatAfter   int64  `json:"heartbeat_after_seconds"`
}

type Receipt struct {
	Version     int           `json:"version"`
	RequestHash string        `json:"request_hash"`
	Result      SessionResult `json:"result"`
}

// SignedReceipt signs the exact decoded Payload bytes, not reserialized JSON.
type SignedReceipt struct {
	KeyID     string `json:"key_id"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

func NewNonce() string {
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		panic("无法获取安全随机数")
	}
	return hex.EncodeToString(nonce[:])
}

func OperationHash(operation Operation) string {
	encoded, _ := json.Marshal(operation)
	return Hash(encoded)
}

func RequestMessage(request Request) []byte {
	unsigned := struct {
		ChallengeID string    `json:"challenge_id"`
		Operation   Operation `json:"operation"`
	}{request.ChallengeID, request.Operation}
	encoded, _ := json.Marshal(unsigned)
	return append([]byte("check-pass/device-proof/v2
"), encoded...)
}

func SignRequest(privateKey ed25519.PrivateKey, challenge Challenge, operation Operation) Request {
	request := Request{ChallengeID: challenge.ID, Operation: operation}
	request.Signature = Encode(ed25519.Sign(privateKey, RequestMessage(request)))
	return request
}

func VerifyRequest(request Request) bool {
	publicKey, err := Decode(request.Operation.PublicKey, ed25519.PublicKeySize)
	if err != nil {
		return false
	}
	signature, err := Decode(request.Signature, ed25519.SignatureSize)
	return err == nil && ed25519.Verify(publicKey, RequestMessage(request), signature)
}

func KeyID(publicKey ed25519.PublicKey) string { return Hash(publicKey) }

func SignReceipt(privateKey ed25519.PrivateKey, request Request, result SessionResult) SignedReceipt {
	receipt, err := SignReceiptWithSigner(privateKey, request, result)
	if err != nil {
		panic(err)
	}
	return receipt
}

func SignReceiptWithSigner(signer crypto.Signer, request Request, result SessionResult) (SignedReceipt, error) {
	publicKey, err := signerPublicKey(signer)
	if err != nil {
		return SignedReceipt{}, err
	}
	payload, _ := json.Marshal(Receipt{Version: Version, RequestHash: Hash(RequestMessage(request)), Result: result})
	message := append([]byte("check-pass/server-receipt/v2
"), payload...)
	signature, err := signer.Sign(rand.Reader, message, crypto.Hash(0))
	if err != nil {
		return SignedReceipt{}, err
	}
	return SignedReceipt{KeyID: KeyID(publicKey), Payload: Encode(payload), Signature: Encode(signature)}, nil
}

func VerifyReceipt(publicKey ed25519.PublicKey, request Request, signed SignedReceipt) (SessionResult, error) {
	if len(publicKey) != ed25519.PublicKeySize || signed.KeyID != KeyID(publicKey) || len(signed.Payload) > 8192 {
		return SessionResult{}, errors.New("回执密钥不受信任或载荷过大")
	}
	payload, err := Decode(signed.Payload, 0)
	if err != nil {
		// Decode requires an exact length; receipt payloads are variable length.
		payload, err = decodeVariable(signed.Payload)
	}
	if err != nil || Encode(payload) != signed.Payload {
		return SessionResult{}, errors.New("回执载荷无效")
	}
	signature, err := Decode(signed.Signature, ed25519.SignatureSize)
	message := append([]byte("check-pass/server-receipt/v2
"), payload...)
	if err != nil || !ed25519.Verify(publicKey, message, signature) {
		return SessionResult{}, errors.New("服务器签名无效")
	}
	var receipt Receipt
	if err := json.Unmarshal(payload, &receipt); err != nil || receipt.Version != Version ||
		receipt.RequestHash != Hash(RequestMessage(request)) {
		return SessionResult{}, errors.New("回执与本次请求不匹配")
	}
	return receipt.Result, nil
}

func decodeVariable(value string) ([]byte, error) {
	return decodeBase64URL(value)
}
