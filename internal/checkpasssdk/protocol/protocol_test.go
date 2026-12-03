package protocol

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"testing"
)

func TestRequestAndReceiptBindings(test *testing.T) {
	devicePublic, devicePrivate, _ := ed25519.GenerateKey(rand.Reader)
	serverPublic, serverPrivate, _ := ed25519.GenerateKey(rand.Reader)
	operation := Operation{Version: Version, Action: "activate", Key: "CP-" + NewNonce(),
		DeviceHash: NewNonce(), PublicKey: Encode(devicePublic), RequestNonce: NewNonce()}
	request := SignRequest(devicePrivate, Challenge{ID: NewNonce()}, operation)
	if !VerifyRequest(request) {
		test.Fatal("valid request rejected")
	}
	result := SessionResult{LicenseID: NewNonce(), SessionToken: NewNonce(), Mode: "permanent", ServerTime: 1800000000, LeaseUntil: 1800000060}
	receipt := SignReceipt(serverPrivate, request, result)
	verified, err := VerifyReceipt(serverPublic, request, receipt)
	if err != nil || verified != result {
		test.Fatalf("valid receipt rejected: %v", err)
	}
	mutations := []func(*Request){
		func(request *Request) { request.ChallengeID = NewNonce() },
		func(request *Request) { request.Operation.Action = "release" },
		func(request *Request) { request.Operation.Key = "CP-" + NewNonce() },
		func(request *Request) { request.Operation.LicenseID = NewNonce() },
		func(request *Request) { request.Operation.SessionToken = NewNonce() },
		func(request *Request) { request.Operation.DeviceHash = NewNonce() },
		func(request *Request) { request.Operation.RequestNonce = NewNonce() },
		func(request *Request) { request.Operation.PublicKey = Encode(serverPublic) },
		func(request *Request) { request.Operation.Version = 1 },
	}
	for _, mutate := range mutations {
		changed := request
		mutate(&changed)
		if VerifyRequest(changed) {
			test.Fatal("tampered request verified")
		}
		if _, err := VerifyReceipt(serverPublic, changed, receipt); err == nil {
			test.Fatal("receipt reused for a different request")
		}
	}
	tampered := receipt
	encoded, _ := json.Marshal(Receipt{Version: Version, RequestHash: Hash(RequestMessage(request)), Result: SessionResult{Mode: "permanent", LeaseUntil: 9999999999}})
	tampered.Payload = Encode(encoded)
	if _, err := VerifyReceipt(serverPublic, request, tampered); err == nil {
		test.Fatal("modified authorization verified")
	}
	if _, err := VerifyReceipt(devicePublic, request, receipt); err == nil {
		test.Fatal("unpinned server key accepted")
	}
}

func TestCanonicalRequestMessage(test *testing.T) {
	request := Request{ChallengeID: "challenge", Operation: Operation{Version: 2, Action: "activate", Key: "key"}}
	expected := "check-pass/device-proof/v2\\n" +
		"{\"challenge_id\":\"challenge\",\"operation\":{\"version\":2,\"action\":\"activate\",\"key\":\"key\",\"license_id\":\"\",\"session_token\":\"\",\"device_hash\":\"\",\"public_key\":\"\",\"request_nonce\":\"\"}}"
	if string(RequestMessage(request)) != expected {
		test.Fatalf("wire format changed: %s", RequestMessage(request))
	}
}
