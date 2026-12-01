package protocol

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

const (
	MaxOfflineFileSize = 2048
	MaxOfflineSeconds  = 10 * 366 * 24 * 3600
	MaxOfflineKeys     = 8
	offlineRequestType = "CPREQ1"
	offlineGrantType   = "CPLIC1"
)

var offlineProduct = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type OfflineDevice struct {
	Product    string
	DeviceHash string
	PublicKey  string
}

type OfflineGrant struct {
	Device    OfflineDevice
	IssuedAt  int64
	ExpiresAt int64
}

func (device OfflineDevice) Valid() bool {
	_, err := Decode(device.PublicKey, ed25519.PublicKeySize)
	return offlineProduct.MatchString(device.Product) && IsHex(device.DeviceHash, 32) && err == nil
}

func (device OfflineDevice) payload() string {
	return strings.Join([]string{device.Product, device.DeviceHash, device.PublicKey}, "\n")
}

func offlineMessage(kind string, payload []byte) []byte {
	return append([]byte("check-pass/offline/"+kind+"\n"), payload...)
}

func signOffline(kind, payload string, signer crypto.Signer) (string, error) {
	signature, err := signer.Sign(rand.Reader, offlineMessage(kind, []byte(payload)), crypto.Hash(0))
	if err != nil {
		return "", err
	}
	return kind + "." + Encode([]byte(payload)) + "." + Encode(signature), nil
}

func readOffline(file, kind string) ([]byte, []byte, error) {
	if len(file) > MaxOfflineFileSize {
		return nil, nil, errors.New("离线文件超过大小限制")
	}
	parts := strings.Split(file, ".")
	if len(parts) != 3 || parts[0] != kind {
		return nil, nil, errors.New("离线文件格式或版本无效")
	}
	payload, err := base64.RawURLEncoding.Strict().DecodeString(parts[1])
	if err != nil || Encode(payload) != parts[1] {
		return nil, nil, errors.New("离线文件内容无效")
	}
	signature, err := Decode(parts[2], ed25519.SignatureSize)
	return payload, signature, err
}

func CreateOfflineRequest(product, deviceHash string, privateKey crypto.Signer) (string, error) {
	device, err := OfflineIdentity(product, deviceHash, privateKey)
	if err != nil {
		return "", err
	}
	return signOffline(offlineRequestType, device.payload(), privateKey)
}

func OfflineIdentity(product, deviceHash string, privateKey crypto.Signer) (OfflineDevice, error) {
	if privateKey == nil {
		return OfflineDevice{}, errors.New("缺少设备身份")
	}
	if key, ok := privateKey.(ed25519.PrivateKey); ok && len(key) != ed25519.PrivateKeySize {
		return OfflineDevice{}, errors.New("设备私钥长度无效")
	}
	publicKey, ok := privateKey.Public().(ed25519.PublicKey)
	device := OfflineDevice{product, deviceHash, Encode(publicKey)}
	if !ok || !device.Valid() {
		return OfflineDevice{}, errors.New("产品名称、设备指纹或设备公钥无效")
	}
	return device, nil
}

func VerifyOfflineRequest(file string) (OfflineDevice, error) {
	payload, signature, err := readOffline(file, offlineRequestType)
	if err != nil {
		return OfflineDevice{}, err
	}
	fields := strings.Split(string(payload), "\n")
	if len(fields) != 3 {
		return OfflineDevice{}, errors.New("设备申请格式无效")
	}
	device := OfflineDevice{fields[0], fields[1], fields[2]}
	key, err := Decode(device.PublicKey, ed25519.PublicKeySize)
	if !device.Valid() || err != nil || !ed25519.Verify(key, offlineMessage(offlineRequestType, payload), signature) {
		return OfflineDevice{}, errors.New("设备申请签名无效")
	}
	return device, nil
}

func (grant OfflineGrant) validPeriod() bool {
	return grant.IssuedAt > 0 && grant.ExpiresAt > grant.IssuedAt &&
		grant.ExpiresAt-grant.IssuedAt <= MaxOfflineSeconds
}

func SignOfflineGrant(grant OfflineGrant, privateKey ed25519.PrivateKey) (string, error) {
	return SignOfflineGrantWithSigner(grant, privateKey)
}

func SignOfflineGrantWithSigner(grant OfflineGrant, signer crypto.Signer) (string, error) {
	if !grant.Device.Valid() || !grant.validPeriod() {
		return "", errors.New("离线授权参数无效")
	}
	if _, err := signerPublicKey(signer); err != nil {
		return "", err
	}
	payload := grant.Device.payload() + "\n" + strconv.FormatInt(grant.IssuedAt, 10) + "\n" + strconv.FormatInt(grant.ExpiresAt, 10)
	return signOffline(offlineGrantType, payload, signer)
}

func VerifyOfflineGrant(file string, serverKey ed25519.PublicKey, device OfflineDevice, now int64) (OfflineGrant, error) {
	return VerifyOfflineGrantWithServerKeys(file, []ed25519.PublicKey{serverKey}, device, now)
}

// VerifyOfflineGrantWithServerKeys supports a rotation window without changing CPLIC1.
func VerifyOfflineGrantWithServerKeys(file string, serverKeys []ed25519.PublicKey, device OfflineDevice, now int64) (OfflineGrant, error) {
	if len(serverKeys) == 0 || len(serverKeys) > MaxOfflineKeys {
		return OfflineGrant{}, errors.New("离线验签须配置 1 至 8 把服务器公钥")
	}
	payload, signature, err := readOffline(file, offlineGrantType)
	if err != nil {
		return OfflineGrant{}, err
	}
	message := offlineMessage(offlineGrantType, payload)
	trusted := false
	for _, serverKey := range serverKeys {
		if len(serverKey) == ed25519.PublicKeySize && ed25519.Verify(serverKey, message, signature) {
			trusted = true
			break
		}
	}
	if !trusted {
		return OfflineGrant{}, errors.New("离线授权签名无效")
	}
	fields := strings.Split(string(payload), "\n")
	if len(fields) != 5 || (OfflineDevice{fields[0], fields[1], fields[2]}) != device || !device.Valid() {
		return OfflineGrant{}, errors.New("离线授权与本机设备或软件不匹配")
	}
	issued, issuedErr := strconv.ParseInt(fields[3], 10, 64)
	expires, expiresErr := strconv.ParseInt(fields[4], 10, 64)
	grant := OfflineGrant{Device: device, IssuedAt: issued, ExpiresAt: expires}
	if issuedErr != nil || expiresErr != nil || !grant.validPeriod() ||
		strconv.FormatInt(issued, 10) != fields[3] || strconv.FormatInt(expires, 10) != fields[4] {
		return OfflineGrant{}, errors.New("离线授权期限无效")
	}
	if now < issued {
		return OfflineGrant{}, errors.New("本机时间早于离线授权签发时间")
	}
	if now >= expires {
		return OfflineGrant{}, errors.New("离线授权已到期，请重新授权")
	}
	return grant, nil
}
