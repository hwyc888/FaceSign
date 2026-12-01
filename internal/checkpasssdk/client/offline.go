package client

import (
	"crypto"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

type OfflineGuard struct {
	path         string
	device       protocol.OfflineDevice
	serverKeys   []ed25519.PublicKey
	mu           sync.Mutex
	anchor       time.Time
	anchorUptime time.Duration
}

// NewOfflineGuard pins a trusted server key. Pass nil for the hosted SDK pin.
// Call Check before each protected entry and regularly during protected work.
func NewOfflineGuard(path, product, deviceHash string, deviceKey crypto.Signer, serverKey ed25519.PublicKey) (*OfflineGuard, error) {
	if serverKey == nil {
		key, err := protocol.Decode(hostedPublicKey, ed25519.PublicKeySize)
		if err != nil {
			return nil, err
		}
		serverKey = ed25519.PublicKey(key)
	}
	return NewOfflineGuardWithServerKeys(path, product, deviceHash, deviceKey, []ed25519.PublicKey{serverKey})
}

// NewOfflineGuardWithServerKeys verifies against an explicit set of trusted keys.
func NewOfflineGuardWithServerKeys(path, product, deviceHash string, deviceKey crypto.Signer, serverKeys []ed25519.PublicKey) (*OfflineGuard, error) {
	if path == "" || len(serverKeys) == 0 || len(serverKeys) > protocol.MaxOfflineKeys {
		return nil, errors.New("必须提供授权文件路径和 1 至 8 把可信服务器公钥")
	}
	trusted := make([]ed25519.PublicKey, len(serverKeys))
	for i, key := range serverKeys {
		if len(key) != ed25519.PublicKeySize {
			return nil, errors.New("可信服务器公钥格式无效")
		}
		trusted[i] = append(ed25519.PublicKey(nil), key...)
	}
	device, err := protocol.OfflineIdentity(product, deviceHash, deviceKey)
	if err != nil {
		return nil, err
	}
	uptime, err := elapsedSinceBoot()
	if err != nil {
		return nil, err
	}
	return &OfflineGuard{path: path, device: device, serverKeys: trusted,
		anchor: time.Now().Round(0), anchorUptime: uptime}, nil
}

// Check rereads and verifies the file. Previous success never authorizes a
// missing, modified or expired file.
func (guard *OfflineGuard) Check() (protocol.OfflineGrant, error) {
	guard.mu.Lock()
	defer guard.mu.Unlock()
	info, err := os.Stat(guard.path)
	if err != nil {
		return protocol.OfflineGrant{}, fmt.Errorf("无法读取离线授权文件：%w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > protocol.MaxOfflineFileSize {
		return protocol.OfflineGrant{}, errors.New("离线授权必须是小型普通文件")
	}
	file, err := os.Open(guard.path)
	if err != nil {
		return protocol.OfflineGrant{}, fmt.Errorf("无法读取离线授权文件：%w", err)
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return protocol.OfflineGrant{}, errors.New("离线授权必须是普通文件")
	}
	content, err := io.ReadAll(io.LimitReader(file, protocol.MaxOfflineFileSize+1))
	if err != nil {
		return protocol.OfflineGrant{}, err
	}
	uptime, err := elapsedSinceBoot()
	if err != nil || uptime < guard.anchorUptime {
		return protocol.OfflineGrant{}, errors.New("无法核对本机时钟")
	}
	now := time.Now().Round(0)
	floor := guard.anchor.Add(uptime - guard.anchorUptime)
	if now.Before(floor) {
		now = floor
	} else {
		guard.anchor, guard.anchorUptime = now, uptime
	}
	return protocol.VerifyOfflineGrantWithServerKeys(string(content), guard.serverKeys, guard.device, now.Unix())
}
